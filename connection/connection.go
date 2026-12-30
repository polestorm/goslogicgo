// Package connection reads the file that tells a slogic program where its database server is. The file is
// called connection.ini and stands in the directory of the program; it belongs to the machine, not to the
// program, and does not travel with the scripts. A program on SQLite has no such file.
//
//	[connection]
//	host = 127.0.0.1
//	user = shop
//	pass = secret
//	base = shop
//
// The password is written in the open. Seal replaces it with a form encrypted with a key of the machine, and
// Config.Reveal reads either form. The package does no input or output: the tool reads and writes the file and
// keeps the key.
package connection

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// File is the name of the connection file in the directory of a program.
const File = "connection.ini"

// KeySize is the length of the key of the machine in bytes.
const KeySize = 32

// sealed stands before an encrypted password; the number is the version of the notation
const sealed = "sealed:1:"

// Config is what a connection file says. Fields the file leaves out are empty.
type Config struct {
	Engine string // "mysql" or "postgresql", in lower case; empty: as the schema of the program says
	Host   string // empty: 127.0.0.1
	Port   int    // zero: the usual port of the engine
	User   string
	Pass   string // as written in the file: open or sealed
	Base   string // the name of the database on the server
}

// Error is a mistake in a connection file.
type Error struct {
	Line int // counted from 1
	Msg  string
}

func (e *Error) Error() string { return fmt.Sprintf("%s:%d: %s", File, e.Line, e.Msg) }

// Parse reads a connection file. Every mistake is reported, in the order of the lines.
func Parse(src []byte) (*Config, []*Error) {
	cfg := &Config{}
	var errs []*Error
	fail := func(line int, format string, args ...any) {
		errs = append(errs, &Error{Line: line, Msg: fmt.Sprintf(format, args...)})
	}
	seen := map[string]bool{}
	section, last := "", 0
	for i, raw := range bytes.Split(src, []byte("\n")) {
		line := i + 1
		key, value, kind := split(string(raw))
		switch kind {
		case lineEmpty:
			continue
		case lineSection:
			last = line
			if section = key; section != "connection" {
				fail(line, "the file has one section, [connection]; found [%s]", key)
			}
			continue
		case lineBad:
			fail(line, "a line is name = value, a [section] or a comment that starts with ; or #")
			continue
		}
		last = line
		if section == "" {
			fail(line, "%s stands before the section [connection]", key)
			continue
		}
		if section != "connection" {
			continue
		}
		if seen[key] {
			fail(line, "%s stands twice", key)
			continue
		}
		seen[key] = true
		switch key {
		case "engine":
			switch cfg.Engine = strings.ToLower(value); cfg.Engine {
			case "mysql", "postgresql":
			case "sqlite":
				fail(line, "a program on SQLite has no connection file: it names its database file in app.slogic")
			default:
				fail(line, "engine is mysql or postgresql, found %q", value)
			}
		case "host":
			cfg.Host = value
		case "port":
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 65535 {
				fail(line, "port is a number from 1 to 65535, found %q", value)
			}
			cfg.Port = n
		case "user":
			cfg.User = value
		case "pass":
			cfg.Pass = value
		case "base":
			cfg.Base = value
		default:
			fail(line, "unknown name %s; the file knows engine, host, port, user, pass and base", key)
		}
	}
	if section == "" {
		fail(1, "the file has no section [connection]")
	} else if cfg.Base == "" && len(errs) == 0 {
		fail(last, "the file does not name the database: base = name")
	}
	return cfg, errs
}

const (
	lineEmpty = iota
	lineSection
	linePair
	lineBad
)

// split takes a line of the file apart. A value in quotes keeps the spaces at its edges.
func split(raw string) (key, value string, kind int) {
	s := strings.TrimSpace(raw)
	switch {
	case s == "" || s[0] == ';' || s[0] == '#':
		return "", "", lineEmpty
	case s[0] == '[':
		if !strings.HasSuffix(s, "]") {
			return "", "", lineBad
		}
		return strings.ToLower(strings.TrimSpace(s[1 : len(s)-1])), "", lineSection
	}
	key, value, ok := strings.Cut(s, "=")
	key = strings.ToLower(strings.TrimSpace(key))
	if !ok || key == "" || strings.ContainsAny(key, " \t") {
		return "", "", lineBad
	}
	value = strings.TrimSpace(value)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		value = value[1 : len(value)-1]
	}
	return key, value, linePair
}

// Sealed reports whether the password of the file is encrypted.
func (c *Config) Sealed() bool { return strings.HasPrefix(c.Pass, sealed) }

// Reveal returns the password: the text of the file, or what its sealed form holds. A sealed password needs the
// key it was sealed with; with another key, such as the key of another machine, Reveal fails.
func (c *Config) Reveal(key []byte) (string, error) {
	if !c.Sealed() {
		return c.Pass, nil
	}
	box, err := base64.RawStdEncoding.DecodeString(c.Pass[len(sealed):])
	if err != nil {
		return "", errors.New("the sealed password of " + File + " is damaged; write the password again")
	}
	gcm, err := newGCM(key)
	if err != nil {
		return "", err
	}
	if len(box) < gcm.NonceSize() {
		return "", errors.New("the sealed password of " + File + " is damaged; write the password again")
	}
	open, err := gcm.Open(nil, box[:gcm.NonceSize()], box[gcm.NonceSize():], []byte(sealed))
	if err != nil {
		return "", errors.New("the password of " + File + " was sealed on another machine; write the password again")
	}
	return string(open), nil
}

// Seal returns the file with its open password replaced by the sealed form; every other byte stays. changed is
// false when the file has no password, an empty one or a sealed one. random gives the bytes that make every
// sealing different.
func Seal(src, key []byte, random io.Reader) (out []byte, changed bool, err error) {
	lines := bytes.SplitAfter(src, []byte("\n"))
	for i, raw := range lines {
		name, value, kind := split(string(raw))
		if kind != linePair || name != "pass" {
			continue
		}
		if value == "" || strings.HasPrefix(value, sealed) {
			return src, false, nil
		}
		gcm, err := newGCM(key)
		if err != nil {
			return nil, false, err
		}
		nonce := make([]byte, gcm.NonceSize())
		if _, err := io.ReadFull(random, nonce); err != nil {
			return nil, false, err
		}
		box := gcm.Seal(nonce, nonce, []byte(value), []byte(sealed))
		// the line keeps its indent, the spelling of the name, the spaces around "=" and the line ending
		text := string(raw)
		eq := strings.Index(text, "=")
		head := text[:eq+1]
		if rest := text[eq+1:]; len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
			head += rest[:1]
		}
		end := text[len(strings.TrimRight(text, "\r\n")):]
		lines[i] = []byte(head + sealed + base64.RawStdEncoding.EncodeToString(box) + end)
		return bytes.Join(lines, nil), true, nil
	}
	return src, false, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("the key of the machine has %d bytes, not %d", len(key), KeySize)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
