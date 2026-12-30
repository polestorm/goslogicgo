package program

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/connection"
	"github.com/polestorm/goslogicgo/sqldb"
)

// PasswordEnv is the environment variable that, when set, gives the password of the database server and
// replaces what the connection file says (ADR 0001, decision 159).
const PasswordEnv = "SLOGIC_DATABASE_PASSWORD"

// openServer connects to the database that the connection file of the program names. It takes the password from the
// environment variable or, when that is not there, from the file; it replaces a plain password in the file with an
// encrypted one.
func (p *Program) openServer(loaded *check.Loaded) (*sql.DB, error) {
	cfg, engine := loaded.Connection, loaded.Schema.Dialect
	if cfg == nil {
		return nil, fmt.Errorf("the schema is for %s, and the directory has no %s; write one:\n\n[connection]\nhost = 127.0.0.1\nuser = …\npass = …\nbase = …\n",
			engine, connection.File)
	}
	pass, fromEnv := os.LookupEnv(PasswordEnv)
	if !fromEnv {
		var err error
		if pass, err = p.filePassword(cfg); err != nil {
			return nil, err
		}
	}
	host := cfg.Host
	if host == "" {
		host = "127.0.0.1"
	}
	port := cfg.Port
	var driver, dsn string
	switch engine {
	case "mysql":
		if port == 0 {
			port = 3306
		}
		c := mysql.NewConfig()
		c.User, c.Passwd, c.Net, c.Addr, c.DBName = cfg.User, pass, "tcp", net.JoinHostPort(host, strconv.Itoa(port)), cfg.Base
		c.ParseTime = true
		driver, dsn = "mysql", c.FormatDSN()
	case "postgresql":
		if port == 0 {
			port = 5432
		}
		u := url.URL{Scheme: "postgres", Host: net.JoinHostPort(host, strconv.Itoa(port)), Path: "/" + cfg.Base}
		switch {
		case cfg.User != "" && pass != "":
			u.User = url.UserPassword(cfg.User, pass)
		case cfg.User != "":
			u.User = url.User(cfg.User)
		}
		driver, dsn = "pgx", u.String()
	default:
		return nil, fmt.Errorf("no driver for the engine %q", engine)
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("the database %s on %s: the connection cannot be made", cfg.Base, host)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("the database %s on %s: %s", cfg.Base, host, strings.ReplaceAll(err.Error(), dsn, "…"))
	}
	if err := p.tables(db, loaded, engine, cfg.Base); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// tables makes sure that the database has the tables of the program. When there is none, it creates them from the
// schema and reads seed.sql, as with a new SQLite file (ADR 0001 point 159). What happens when the tables are other
// than in the schema is said by Program.Schema (point 164).
func (p *Program) tables(db *sql.DB, loaded *check.Loaded, engine, base string) error {
	made, found, err := Ensure(db, p.Dir, loaded, engine, base)
	if err != nil {
		return err
	}
	if made && p.Log != nil {
		p.Log(fmt.Sprintf("the database %s had no tables of the program: made them from the schema", base))
	}
	return p.settle(db, loaded, engine, base, found)
}

// Ensure makes the tables of the program in a database that has none of them, and fills them from seed.sql;
// made reports that it did. A database that has tables of the program is compared with the schema and left
// as it is: found is what differs.
func Ensure(db *sql.DB, dir string, loaded *check.Loaded, engine, name string) (made bool, found *sqldb.Difference, err error) {
	found, err = sqldb.Compare(context.Background(), db, loaded.Schema, engine)
	if err != nil {
		return false, nil, fmt.Errorf("the database %s: %v", name, err)
	}
	if found.Tables == 0 {
		return true, &sqldb.Difference{}, CreateFor(db, dir, loaded, engine)
	}
	return false, found, nil
}

// filePassword returns the password from the connection file. It replaces a plain password in the file with one
// encrypted with the key of the machine; when that fails (no settings directory, a read-only file), the program starts
// with the plain password and gives a warning.
func (p *Program) filePassword(cfg *connection.Config) (string, error) {
	if cfg.Pass == "" {
		return "", nil
	}
	if cfg.Sealed() {
		key, err := p.machineKey(false)
		if err != nil {
			return "", fmt.Errorf("the password of %s is sealed, and the key of this machine cannot be read (%v); write the password again or set %s",
				connection.File, err, PasswordEnv)
		}
		return cfg.Reveal(key)
	}
	if err := p.seal(); err != nil && p.Log != nil {
		p.Log(fmt.Sprintf("warning: the password in %s stays in the open: %v", connection.File, err))
	}
	return cfg.Pass, nil
}

func (p *Program) seal() error {
	key, err := p.machineKey(true)
	if err != nil {
		return err
	}
	path := filepath.Join(p.Dir, connection.File)
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	out, changed, err := connection.Seal(src, key, rand.Reader)
	if err != nil || !changed {
		return err
	}
	// first a file next to it, then the replacement: an interrupted write does not leave half a file
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// machineKey reads the key of the machine from the settings directory of the user; create makes it when it is not there.
func (p *Program) machineKey(create bool) ([]byte, error) {
	dir := p.KeyDir
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(base, "slogic")
	}
	path := filepath.Join(dir, "machine.key")
	key, err := os.ReadFile(path)
	if err == nil {
		if len(key) != connection.KeySize {
			return nil, fmt.Errorf("%s is not a key of %d bytes", path, connection.KeySize)
		}
		return key, nil
	}
	if !create || !os.IsNotExist(err) {
		return nil, err
	}
	key = make([]byte, connection.KeySize)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	// The key is made in a temporary file and gets its proper name only when it is complete (linking refuses when the
	// file is already there): a second program starting at the same moment will not read a half-written key, and an
	// interrupted write will not leave a damaged file under the proper name.
	tmp, err := os.CreateTemp(dir, "machine.key.*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return nil, err
	}
	if _, err := tmp.Write(key); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	if err := os.Link(tmp.Name(), path); err != nil {
		if os.IsExist(err) {
			return p.machineKey(false) // somebody was first: their key counts
		}
		return nil, err
	}
	return key, nil
}
