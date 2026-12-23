package main

import (
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/polestorm/goslogicgo/tools/demo/program"
)

// TestServerProgram: program z plikiem połączenia rusza na żywym serwerze (tylko z SLOGIC_TEST_ENGINE). Hasło
// zapisane jawnie znika z pliku przy pierwszym uruchomieniu, zmienna środowiska wygrywa z plikiem, a w pustej
// bazie program sam zakłada tabele.
// REQ: CONN-003
func TestServerProgram(t *testing.T) {
	engine := liveEngine()
	if engine == "sqlite" {
		t.Skip("needs SLOGIC_TEST_ENGINE")
	}
	db := liveDatabase(t, engine, "server")
	var base, host, port, user, real string
	switch engine {
	case "mysql":
		cfg, _ := mysql.ParseDSN(os.Getenv("SLOGIC_TEST_MYSQL"))
		host, port, _ = net.SplitHostPort(cfg.Addr)
		user, real = cfg.User, cfg.Passwd
		db.QueryRow("SELECT DATABASE()").Scan(&base)
	case "postgresql":
		u, err := url.Parse(os.Getenv("SLOGIC_TEST_POSTGRES"))
		if err != nil {
			t.Fatal(err)
		}
		host, port, user = u.Hostname(), u.Port(), u.User.Username()
		real, _ = u.User.Password()
		db.QueryRow("SELECT current_database()").Scan(&base)
	}
	if base == "" {
		t.Fatal("the test database has no name")
	}

	dir := t.TempDir()
	files, _ := filepath.Glob("../../examples/cards/*")
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		text := string(src)
		switch filepath.Base(f) {
		case "app.slogic":
			text = strings.Replace(text, `database "cards.db" schema`, "database schema", 1)
		case "schema.sql":
			text = strings.Replace(text, "schema for sqlite;", "schema for "+engine+";", 1)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(f)), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const open = "s3cret-word"
	ini := "; test\n[connection]\nhost = " + host + "\n"
	if port != "" {
		ini += "port = " + port + "\n"
	}
	if user != "" {
		ini += "user = " + user + "\n"
	}
	ini += "pass = " + open + "\nbase = " + base + "\n"
	iniPath := filepath.Join(dir, "connection.ini")
	if err := os.WriteFile(iniPath, []byte(ini), 0o600); err != nil {
		t.Fatal(err)
	}
	if old, set := os.LookupEnv(program.PasswordEnv); set {
		os.Unsetenv(program.PasswordEnv)
		t.Cleanup(func() { os.Setenv(program.PasswordEnv, old) })
	}

	var log []string
	keys := t.TempDir()
	build := func(p *program.Program) error {
		p.Dir, p.Log = dir, func(line string) { log = append(log, line) }
		defer p.Close()
		_, err := p.Build()
		return err
	}

	// bez zgody na serwery narzędzie uruchamia tylko SQLite
	if err := build(&program.Program{}); err == nil || !strings.Contains(err.Error(), "SQLite programs") {
		t.Fatalf("without Servers: %v", err)
	}
	// pierwsze uruchomienie: hasło w pliku zostaje zaszyfrowane. Hasło jest zmyślone: MySQL je odrzuca,
	// a lokalny PostgreSQL haseł nie sprawdza i program rusza
	err := build(&program.Program{Servers: true, KeyDir: keys})
	if (err == nil) != (engine == "postgresql") {
		t.Fatalf("the first start: %v", err)
	}
	if err == nil {
		err = errors.New("")
	}
	sealed, _ := os.ReadFile(iniPath)
	if strings.Contains(string(sealed), open) || !strings.Contains(string(sealed), "pass = sealed:1:") {
		t.Fatalf("the password was not sealed:\n%s", sealed)
	}
	if strings.Replace(string(sealed), "pass = sealed", "", 1) == string(sealed) || !strings.HasPrefix(string(sealed), "; test\n[connection]\nhost = ") {
		t.Errorf("the rest of the file changed:\n%s", sealed)
	}
	if strings.Contains(err.Error(), open) || strings.Contains(strings.Join(log, "\n"), open) {
		t.Errorf("the password is in a message: %v %v", err, log)
	}
	if info, _ := os.Stat(filepath.Join(keys, "machine.key")); info == nil || info.Size() != 32 {
		t.Error("no key of the machine")
	}

	// zmienna środowiska wygrywa z plikiem; pusta baza dostaje tabele i wiersze z seed.sql
	t.Setenv(program.PasswordEnv, real)
	if err := build(&program.Program{Servers: true, KeyDir: keys}); err != nil {
		t.Fatal(err, log)
	}
	if !strings.Contains(strings.Join(log, "\n"), "made them from the schema") {
		t.Errorf("no word about the new tables: %v", log)
	}
	var books int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + quoted(engine, "Books")).Scan(&books); err != nil || books != 5 {
		t.Errorf("books: %d, %v", books, err)
	}
	// drugie uruchomienie zastaje tabele i niczego nie zakłada
	if err := build(&program.Program{Servers: true, KeyDir: keys}); err != nil {
		t.Fatal(err)
	}
	if db.QueryRow("SELECT COUNT(*) FROM " + quoted(engine, "Books")).Scan(&books); books != 5 {
		t.Errorf("books after the second start: %d", books)
	}
	// baza z częścią tabel: program rusza, ostrzega listą zmian i niczego nie naprawia
	extra := "\ncreate table Shelves (Id int primary key);\n"
	schemaPath := filepath.Join(dir, "schema.sql")
	text, _ := os.ReadFile(schemaPath)
	os.WriteFile(schemaPath, append(text, extra...), 0o644)
	log = nil
	if err := build(&program.Program{Servers: true, KeyDir: keys}); err != nil {
		t.Errorf("a database with a part of the tables: %v", err)
	}
	for _, part := range []string{"warning: the database", "differs from the schema", "change.table-add Shelves", "CREATE TABLE"} {
		if !strings.Contains(strings.Join(log, "\n"), part) {
			t.Errorf("no %q in: %v", part, log)
		}
	}
	var shelves int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + quoted(engine, "Shelves")).Scan(&shelves); err == nil {
		t.Error("the start made the missing table")
	}
	os.WriteFile(schemaPath, text, 0o644)

	// inna maszyna (inny klucz): hasło trzeba wpisać od nowa
	os.Unsetenv(program.PasswordEnv)
	if err := build(&program.Program{Servers: true, KeyDir: t.TempDir()}); err == nil || !strings.Contains(err.Error(), "write the password again") {
		t.Errorf("another machine: %v", err)
	}
}

func quoted(engine, name string) string {
	if engine == "mysql" {
		return "`" + name + "`"
	}
	return `"` + name + `"`
}

// TestSchemaDiffers: istniejącego pliku SQLite program nie zmienia. Baza zgodna ze schematem rusza bez słowa,
// a gdy schemat dostał kolumnę i stracił inną, program rusza i ostrzega: podaje różnice ze skryptem zmian,
// w którym usunięcie kolumny stoi jako komentarz.
// REQ: SQLDB-003
func TestSchemaDiffers(t *testing.T) {
	dir := t.TempDir()
	files, _ := filepath.Glob("../../examples/cards/*")
	for _, f := range files {
		if strings.HasSuffix(f, ".db") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(f)), src, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var log []string
	build := func() error {
		log = nil
		p := &program.Program{Dir: dir, Log: func(line string) { log = append(log, line) }}
		defer p.Close()
		_, err := p.Build()
		return err
	}
	if err := build(); err != nil {
		t.Fatalf("a new file: %v", err)
	}
	if err := build(); err != nil || len(log) != 0 {
		t.Fatalf("the file the program made itself: %v, %v", err, log)
	}
	schemaPath := filepath.Join(dir, "schema.sql")
	text, _ := os.ReadFile(schemaPath)
	changed := strings.Replace(string(text), "    Shelf  text,\n", "    Pages  int,\n", 1)
	if changed == string(text) {
		t.Fatal("the example schema has no Shelf column any more")
	}
	os.WriteFile(schemaPath, []byte(changed), 0o644)
	build()
	for _, part := range []string{"warning: the database", "differs from the schema", "change.column-add Books.Pages", "change.column-drop Books.Shelf", "ADD COLUMN \"Pages\"", "-- "} {
		if !strings.Contains(strings.Join(log, "\n"), part) {
			t.Errorf("no %q in: %v", part, log)
		}
	}
	os.WriteFile(schemaPath, text, 0o644)
	if err := build(); err != nil {
		t.Errorf("the old schema again: %v", err)
	}
}
