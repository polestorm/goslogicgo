package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/cmd/slogic/compile"
)

// REQ: DEP-006
func TestFileName(t *testing.T) {
	for target, want := range map[string]string{
		"windows-amd64": "slrun-windows-amd64.exe",
		"macos-arm64":   "slrun-macos-arm64",
		"linux-arm64":   "slrun-linux-arm64",
	} {
		if got, _, _, err := fileName(target); err != nil || got != want {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
	for _, target := range []string{"darwin-arm64", "windows", "linux-386", "amiga-amd64"} {
		if _, _, _, err := fileName(target); err == nil {
			t.Errorf("%s was accepted", target)
		}
	}
	// a wrong target stops the work before anything is made
	dir := filepath.Join(t.TempDir(), "out")
	if err := build(dir, []string{"linux-amd64", "beos-amd64"}); err == nil {
		t.Fatal("a wrong target was accepted")
	}
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("the directory was made for a wrong list of targets")
	}
}

// REQ: DEP-006
func TestSums(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "slrun-windows-amd64.exe"), []byte("b"), 0o644)
	os.WriteFile(filepath.Join(dir, "slrun-linux-amd64"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644)
	if err := writeSums(dir); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
	want := "ca978112ca1bbdcafac231b39a23dc4da786eff8147c4e72b9807785afee48bb  slrun-linux-amd64\n" +
		"3e23e8160039594a33894f6564e1b1348bbd7a0088d42c4acb73eeaed59c009d  slrun-windows-amd64.exe\n"
	if string(got) != want {
		t.Fatalf("SHA256SUMS:\n%s", strings.TrimSpace(string(got)))
	}
}

// Next to the slrun files lie the licences of Go and of all modules, every text once, the same way every time.
//
// REQ: DEP-009
func TestLicenses(t *testing.T) {
	text, err := compile.Licenses("..", nil)
	if err != nil {
		t.Fatal(err)
	}
	again, err := compile.Licenses("..", nil)
	if err != nil || !bytes.Equal(text, again) {
		t.Errorf("two runs differ (%v)", err)
	}
	for _, want := range []string{"\nGo 1.", "\ngithub.com/go-sql-driver/mysql v", "\nmodernc.org/sqlite v", "\ngithub.com/polestorm/goslogicgo/tools/slrun\n",
		"(sform/assets/icons-LICENSE.txt)", "OFL-lato.txt)", "Mozilla Public License Version 2.0"} {
		if !strings.Contains(string(text), want) {
			t.Errorf("no %q", want)
		}
	}
	if n := strings.Count(string(text), "TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION"); n != 1 {
		t.Errorf("the Apache licence stands %d times", n)
	}
	if strings.Contains(string(text), "Without a licence file") {
		t.Errorf("%.600s", text)
	}
}
