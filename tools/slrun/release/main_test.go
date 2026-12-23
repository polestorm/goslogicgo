package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	// zły cel zatrzymuje pracę, zanim cokolwiek powstanie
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
