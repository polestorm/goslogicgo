//go:build sform

package command

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// program copies an example to a temporary directory and adds what is left after the work of the author
func program(t *testing.T, example string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), example)
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "..", "examples", example))); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"cards.db":      "author's rows",
		"migration.sql": "-- slogic migration: x\n",
		"notes.txt":     "private",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "migrations"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func build(args ...string) (code int, out, errs string) {
	var o, e bytes.Buffer
	code = Build(args, nil, &o, &e)
	return code, o.String(), e.String()
}

func exists(parts ...string) bool {
	_, err := os.Stat(filepath.Join(parts...))
	return err == nil
}

// REQ: DEP-001
func TestBuildCopiesTheProgramOnly(t *testing.T) {
	dir := program(t, "cards")
	code, out, errs := build(dir)
	if code != 0 {
		t.Fatalf("build: %d\n%s%s", code, out, errs)
	}
	dest := filepath.Join(dir, "dist", "cards")
	for _, name := range []string{"app.slogic", "CardForm.slogic", "CardForm.sform.xml", "schema.sql"} {
		if !exists(dest, name) {
			t.Errorf("%s is missing in the package", name)
		}
	}
	for _, name := range []string{"cards.db", "connection.ini", "migration.sql", "notes.txt", "migrations", "dist", "README.md", "CardForm.sdata.xml"} {
		if exists(dest, name) {
			t.Errorf("%s went into the package", name)
		}
	}
	if !strings.Contains(out, "left out") || !strings.Contains(out, "cards.db") || !strings.Contains(out, "notes.txt") {
		t.Errorf("the files left out are not named:\n%s", out)
	}
	if exists(dir, "dist", "slrun") {
		t.Error("a runner without -os")
	}

	// a file removed from the source disappears from the package at the next build, and a database created in the package stays
	os.WriteFile(filepath.Join(dest, "Old.slogic"), []byte("// stale"), 0o644)
	os.WriteFile(filepath.Join(dest, "cards.db"), []byte("trial rows"), 0o644)
	if code, out, errs := build(dir); code != 0 {
		t.Fatalf("second build: %d\n%s%s", code, out, errs)
	}
	if exists(dest, "Old.slogic") {
		t.Error("a file that is no longer in the program stayed in the package")
	}
	if got, _ := os.ReadFile(filepath.Join(dest, "cards.db")); string(got) != "trial rows" {
		t.Errorf("the database in the package was touched: %q", got)
	}
	// a build does not take its own result for a part of the program
	if exists(dest, "dist") {
		t.Error("the package holds a package")
	}
}

// REQ: DEP-001
func TestBuildRefusesAProgramWithErrors(t *testing.T) {
	dir := program(t, "cards")
	os.WriteFile(filepath.Join(dir, "Broken.slogic"), []byte("window [Nowhere] { on open { x = ; } }\n"), 0o644)
	code, _, errs := build(dir)
	if code != 1 || !strings.Contains(errs, "Broken.slogic") || !strings.Contains(errs, "nothing was built") {
		t.Fatalf("build: %d\n%s", code, errs)
	}
	if exists(dir, "dist") {
		t.Error("a package of a program with errors")
	}
}

// REQ: DEP-002
func TestBuildAddsTheRunner(t *testing.T) {
	dir := program(t, "cards")
	runner := filepath.Join(t.TempDir(), "slrun-windows-amd64.exe")
	os.WriteFile(runner, []byte("MZ runner"), 0o644)
	code, out, errs := build("-os", "windows", "-runner", runner, dir)
	if code != 0 {
		t.Fatalf("build: %d\n%s%s", code, out, errs)
	}
	got, err := os.ReadFile(filepath.Join(dir, "dist", "windows", "slrun.exe"))
	if err != nil || string(got) != "MZ runner" {
		t.Fatalf("runner: %q, %v", got, err)
	}
	if !exists(dir, "dist", "windows", "cards", "app.slogic") {
		t.Error("the program is not next to the runner")
	}

	// another output directory and a system without a file extension
	outDir := filepath.Join(t.TempDir(), "pack")
	if code, out, errs := build("-os", "linux", "-runner", runner, "-o", outDir, dir); code != 0 {
		t.Fatalf("build -o: %d\n%s%s", code, out, errs)
	}
	info, err := os.Stat(filepath.Join(outDir, "slrun"))
	if err != nil || runtime.GOOS != "windows" && info.Mode().Perm()&0o100 == 0 { // Windows has no such bit
		t.Fatalf("runner for linux: %v, %v", info, err)
	}
	if !exists(outDir, "cards", "app.slogic") {
		t.Error("the program is not in the directory given with -o")
	}

	// without the file for the system nothing is made, and the message says where it was looked for
	code, _, errs = build("-os", "macos", "-o", filepath.Join(t.TempDir(), "none"), dir)
	if code != 1 || !strings.Contains(errs, "slrun-macos-arm64") || !strings.Contains(errs, "runners") {
		t.Fatalf("missing runner: %d\n%s", code, errs)
	}
	if code, _, errs := build("-os", "amiga", dir); code != 1 || !strings.Contains(errs, "deploy.system") {
		t.Fatalf("unknown system: %d\n%s", code, errs)
	}
}

// REQ: DEP-003
func TestBuildConnection(t *testing.T) {
	dir := program(t, "server")
	// the connection file of the author stays with the author
	os.WriteFile(filepath.Join(dir, "connection.ini"), []byte("[connection]\nuser = author\npass = secret\nbase = dev\n"), 0o600)
	code, out, errs := build(dir)
	if code != 0 {
		t.Fatalf("build: %d\n%s%s", code, out, errs)
	}
	if exists(dir, "dist", "server", "connection.ini") {
		t.Fatal("the author's connection file went into the package")
	}
	if !strings.Contains(out, "has no connection.ini") {
		t.Errorf("no note about the missing connection file:\n%s", out)
	}

	file := filepath.Join(t.TempDir(), "client.ini")
	text := "[connection]\nhost = db.example\nuser = cards\npass = open-text\nbase = cards\n"
	os.WriteFile(file, []byte(text), 0o644)
	if code, out, errs := build("-connection", file, dir); code != 0 {
		t.Fatalf("build: %d\n%s%s", code, out, errs)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "dist", "server", "connection.ini"))
	if string(got) != text {
		t.Fatalf("connection.ini in the package: %q", got)
	}

	// the next build without a connection file does not leave the old password in the package
	again := filepath.Join(t.TempDir(), "again")
	if code, out, errs := build("-connection", file, "-o", again, dir); code != 0 {
		t.Fatalf("build: %d\n%s%s", code, out, errs)
	}
	if code, out, errs := build("-o", again, dir); code != 0 || !strings.Contains(out, "removed") {
		t.Fatalf("build: %d\n%s%s", code, out, errs)
	}
	if exists(again, "server", "connection.ini") {
		t.Error("the connection file of an earlier build stayed in the package")
	}

	local := program(t, "cards")
	if code, _, errs := build("-connection", file, local); code != 1 || !strings.Contains(errs, "program.connection") {
		t.Fatalf("a connection file for a program on SQLite: %d\n%s", code, errs)
	}
	if exists(local, "dist", "cards", "connection.ini") {
		t.Error("the refused connection file stayed in the package")
	}

	bad := filepath.Join(t.TempDir(), "bad.ini")
	os.WriteFile(bad, []byte("[connection]\nwho = me\n"), 0o644)
	if code, _, errs := build("-connection", bad, dir); code != 1 || !strings.Contains(errs, "bad.ini") {
		t.Fatalf("a wrong connection file: %d\n%s", code, errs)
	}

	// a password encrypted with the key of the author's machine would be unreadable for the recipient
	sealed := filepath.Join(t.TempDir(), "sealed.ini")
	os.WriteFile(sealed, []byte("[connection]\nuser = cards\npass = sealed:1:AAAA\nbase = cards\n"), 0o644)
	if code, _, errs := build("-connection", sealed, "-o", filepath.Join(t.TempDir(), "s"), dir); code != 1 || !strings.Contains(errs, "sealed") {
		t.Fatalf("a sealed password: %d\n%s", code, errs)
	}
}
