package run

import (
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
)

// TestPassword: the PBKDF2-HMAC-SHA-256 vector of RFC 7914 §11 (password "passwd", salt "salt", 1 iteration; the first
// 32 bytes of the key), writing a hash and verifying it, rejecting hashes in a wrong form.
// REQ: RUN-023
func TestPassword(t *testing.T) {
	key, _ := hex.DecodeString("55ac046e56e3089fec1691c22544b605f94185216dde0465e68b9d57c20dacbc")
	enc := base64.RawStdEncoding
	vector := "pbkdf2-sha256$1$" + enc.EncodeToString([]byte("salt")) + "$" + enc.EncodeToString(key)
	if got, err := hashPassword("passwd", []byte("salt"), 1); err != nil || got != vector {
		t.Errorf("RFC 7914 vector:\n  got  %s %v\n  want %s", got, err, vector)
	}
	if !verifyPassword("passwd", vector) || verifyPassword("Passwd", vector) {
		t.Error("the RFC 7914 vector does not verify as it should")
	}
	stored, err := hashPassword("zażółć gęślą", []byte("0123456789abcdef"), 1000)
	if err != nil || !verifyPassword("zażółć gęślą", stored) || verifyPassword("zazolc gesla", stored) {
		t.Errorf("own record: %s %v", stored, err)
	}
	for _, bad := range []string{
		"", "passwd", "md5$1$c2FsdA$AAAA", "pbkdf2-sha256$0$c2FsdA$AAAA", "pbkdf2-sha256$x$c2FsdA$AAAA",
		"pbkdf2-sha256$99999999999$c2FsdA$AAAA", "pbkdf2-sha256$1$***$AAAA", "pbkdf2-sha256$1$c2FsdA$",
		"pbkdf2-sha256$1$c2FsdA", strings.Replace(vector, "$1$", "$2$", 1),
	} {
		if verifyPassword("passwd", bad) {
			t.Errorf("%q verifies", bad)
		}
	}
}

// In a script: passwordHash takes the salt from the program that runs it, an empty password has no hash, and without a
// source of randomness the machine stops; the cost of the computation counts towards the limit of steps of the event.
// REQ: RUN-023
func TestPasswordInScript(t *testing.T) {
	fixed := func(b []byte) (int, error) {
		for i := range b {
			b[i] = byte(i)
		}
		return len(b), nil
	}
	body := `on click in [Go] { let $h = passwordHash([Name] ?? ""); [Out] = "{passwordVerify("tajne", $h)} {passwordVerify("inne", $h)} {$h.isEmpty}"; }`
	in, w, _ := start(t, body, Options{Random: fixed})
	if err := in.Handle("W", "create", nil); err != nil {
		t.Fatal(err)
	}
	w.props["name.value"] = "tajne"
	if err := in.Handle("Go", "click", nil); err != nil || w.props["out.value"] != "true false false" {
		t.Errorf("hash and verify: %v %v", w.props["out.value"], err)
	}
	w.props["name.value"] = nil
	if err := in.Handle("Go", "click", nil); err != nil || w.props["out.value"] != "false false true" {
		t.Errorf("empty password: %v %v", w.props["out.value"], err)
	}
	// without a source of randomness
	in, w, _ = start(t, `on click in [Go] { [Out] = passwordHash("x"); }`, Options{})
	in.Handle("W", "create", nil)
	if err := in.Handle("Go", "click", nil); err == nil || !strings.Contains(err.Error(), "random") {
		t.Errorf("no source of random bytes: %v", err)
	}
	// the limit of steps: one verification costs more than the event was given
	in, _, _ = start(t, `on click in [Go] { [Out] = "{passwordVerify("x", "y")}"; }`, Options{MaxSteps: 100})
	in.Handle("W", "create", nil)
	if err := in.Handle("Go", "click", nil); err == nil || !strings.Contains(err.Error(), "steps") {
		t.Errorf("step limit: %v", err)
	}
}
