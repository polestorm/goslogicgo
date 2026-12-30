package connection

import (
	"bytes"
	"strings"
	"testing"
)

const sample = "; where the shop keeps its data\r\n[Connection]\r\n  Host = db.example\n\tport=3307\nuser = shop\npass =  secret word \nbase = shop\n# end"

// REQ: CONN-001
func TestParse(t *testing.T) {
	cfg, errs := Parse([]byte(sample))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if *cfg != (Config{Host: "db.example", Port: 3307, User: "shop", Pass: "secret word", Base: "shop"}) {
		t.Errorf("got %+v", *cfg)
	}
	if cfg, _ := Parse([]byte("[connection]\nbase=x\npass = \" a \"\nengine = MySQL")); cfg.Pass != " a " || cfg.Engine != "mysql" {
		t.Errorf("got %+v", *cfg)
	}
	for src, want := range map[string]string{
		"":                                   "no section",
		"base = x":                           "before the section",
		"[other]\nbase = x":                  "one section",
		"[connection]\nbase = x\nbase = y":   "twice",
		"[connection]\nbase = x\ncolour = 1": "unknown name colour",
		"[connection]\nbase = x\nport = abc": "port is a number",
		"[connection]\nuser = x":             "does not name the database",
		"[connection]\nbase x":               "name = value",
		"[connection]\nengine = sqlite":      "no connection file",
		"[connection]\nengine = oracle":      "mysql or postgresql",
	} {
		_, errs := Parse([]byte(src))
		if len(errs) == 0 || !strings.Contains(errs[0].Error(), want) {
			t.Errorf("%q: got %v, want %q", src, errs, want)
		}
	}
}

// REQ: CONN-002
func TestSeal(t *testing.T) {
	key := bytes.Repeat([]byte{7}, KeySize)
	out, changed, err := Seal([]byte(sample), key, bytes.NewReader(bytes.Repeat([]byte{1}, 64)))
	if err != nil || !changed {
		t.Fatal(changed, err)
	}
	if strings.Contains(string(out), "secret") {
		t.Fatalf("the password is still in the file:\n%s", out)
	}
	// the rest of the file stays byte for byte
	before, after := strings.Split(sample, "\n"), strings.Split(string(out), "\n")
	if len(before) != len(after) {
		t.Fatalf("lines: %d, then %d", len(before), len(after))
	}
	for i := range before {
		if isPass := strings.HasPrefix(before[i], "pass"); isPass != (before[i] != after[i]) {
			t.Errorf("line %d: %q became %q", i+1, before[i], after[i])
		}
	}
	if !strings.HasPrefix(after[5], "pass = sealed:1:") {
		t.Errorf("got %q", after[5])
	}
	cfg, errs := Parse(out)
	if len(errs) > 0 || !cfg.Sealed() {
		t.Fatal(errs, cfg)
	}
	if pass, err := cfg.Reveal(key); err != nil || pass != "secret word" {
		t.Errorf("got %q, %v", pass, err)
	}
	if _, err := cfg.Reveal(bytes.Repeat([]byte{8}, KeySize)); err == nil || !strings.Contains(err.Error(), "another machine") {
		t.Errorf("another key: %v", err)
	}
	// the second time changes nothing; neither does a file without a password
	if again, changed, _ := Seal(out, key, bytes.NewReader(nil)); changed || !bytes.Equal(again, out) {
		t.Error("a sealed file was sealed again")
	}
	if _, changed, _ := Seal([]byte("[connection]\nbase = x\npass =\n"), key, bytes.NewReader(nil)); changed {
		t.Error("an empty password was sealed")
	}
	open := Config{Pass: "plain"}
	if pass, _ := open.Reveal(nil); pass != "plain" {
		t.Errorf("got %q", pass)
	}
	if _, _, err := Seal([]byte(sample), []byte("short"), bytes.NewReader(nil)); err == nil {
		t.Error("a short key was accepted")
	}
}
