package runner

import (
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/polestorm/goslogicgo/sqldb"
	"github.com/polestorm/goslogicgo/tools/slrun/program"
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
	files, _ := filepath.Glob("../../../examples/cards/*")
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
	// baza z częścią tabel: program nie rusza, zapisuje plik zmian i niczego nie naprawia
	extra := "\ncreate table Shelves (Id int primary key);\n"
	schemaPath := filepath.Join(dir, "schema.sql")
	text, _ := os.ReadFile(schemaPath)
	os.WriteFile(schemaPath, append(text, extra...), 0o644)
	err = build(&program.Program{Servers: true, KeyDir: keys})
	var differs *program.SchemaError
	if !errors.As(err, &differs) || !strings.Contains(err.Error(), "change.table-add Shelves") {
		t.Fatalf("a database with a part of the tables: %v", err)
	}
	file, _ := os.ReadFile(filepath.Join(dir, program.MigrationFile))
	if !strings.Contains(string(file), "CREATE TABLE") || !strings.Contains(string(file), "class safe") {
		t.Errorf("the file with the changes:\n%s", file)
	}
	var shelves int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + quoted(engine, "Shelves")).Scan(&shelves); err == nil {
		t.Error("the start made the missing table")
	}
	// z przełącznikiem „ignore” rusza na bazie takiej, jaka jest, i ostrzega
	log = nil
	if err := build(&program.Program{Servers: true, KeyDir: keys, Schema: program.SchemaIgnore}); err != nil {
		t.Errorf("ignore: %v", err)
	}
	if !strings.Contains(strings.Join(log, "\n"), "warning: the database") {
		t.Errorf("no warning: %v", log)
	}
	// polecenie migrate wykonuje plik: tabela powstaje, plik znika, program rusza
	mp := &program.Program{Dir: dir, Servers: true, KeyDir: keys}
	if made, left, err := mp.Migrate(); err != nil || made != 1 || len(left.Steps) != 0 {
		t.Fatalf("migrate: %d, %v, %v", made, left, err)
	}
	if _, err := os.Stat(filepath.Join(dir, program.MigrationFile)); err == nil {
		t.Error("the file with the changes stayed")
	}
	if err := build(&program.Program{Servers: true, KeyDir: keys}); err != nil {
		t.Errorf("after the migration: %v", err)
	}
	// stary schemat: tabela Shelves jest w bazie cudza i nie przeszkadza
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

// TestSchemaDiffers: istniejącego pliku SQLite program sam nie zmienia. Baza zgodna ze schematem rusza bez
// słowa. Gdy schemat dostał kolumnę i stracił inną, program nie rusza i zapisuje plik zmian, w którym usunięcie
// kolumny stoi jako komentarz; pliku, który ktoś poprawił, nie nadpisuje. „ignore” rusza z ostrzeżeniem,
// „apply” robi zmiany, które nie gubią danych, a migrate wykonuje plik i porównuje ponownie.
// REQ: SQLDB-003
// REQ: SQLDB-004
// REQ: SQLDB-005
func TestSchemaDiffers(t *testing.T) {
	dir := t.TempDir()
	files, _ := filepath.Glob("../../../examples/cards/*")
	for _, f := range files {
		if strings.HasSuffix(f, ".db") || strings.HasSuffix(f, program.MigrationFile) {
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
	build := func(mode string) error {
		log = nil
		p := &program.Program{Dir: dir, Schema: mode, Log: func(line string) { log = append(log, line) }}
		defer p.Close()
		_, err := p.Build()
		return err
	}
	if err := build(""); err != nil {
		t.Fatalf("a new file: %v", err)
	}
	if err := build(""); err != nil || len(log) != 0 {
		t.Fatalf("the file the program made itself: %v, %v", err, log)
	}
	schemaPath := filepath.Join(dir, "schema.sql")
	text, _ := os.ReadFile(schemaPath)
	changed := strings.Replace(string(text), "    Shelf  text,\n", "    Pages  int,\n", 1)
	if changed == string(text) {
		t.Fatal("the example schema has no Shelf column any more")
	}
	os.WriteFile(schemaPath, []byte(changed), 0o644)
	migration := filepath.Join(dir, program.MigrationFile)
	err := build("")
	var differs *program.SchemaError
	if !errors.As(err, &differs) || len(differs.Found.Steps) != 2 || differs.File != migration {
		t.Fatalf("a database that differs from the schema: %v", err)
	}
	file, _ := os.ReadFile(migration)
	for _, part := range []string{"-- slogic migration: cards.db (sqlite), 2 changes", "-- database state: ", "change.column-add Books.Pages", "class destructive",
		"\nALTER TABLE \"Books\" ADD COLUMN \"Pages\"", "\n-- ALTER TABLE \"Books\" DROP COLUMN \"Shelf\";"} {
		if !strings.Contains(string(file), part) {
			t.Errorf("no %q in:\n%s", part, file)
		}
	}
	// poprawiony plik zostaje przy następnym uruchomieniu
	edited := string(file) + "-- my note\n"
	os.WriteFile(migration, []byte(edited), 0o644)
	build("")
	if now, _ := os.ReadFile(migration); string(now) != edited {
		t.Error("the start wrote over an edited file")
	}
	// ignore: rusza i ostrzega
	if err := build(program.SchemaIgnore); err != nil || !strings.Contains(strings.Join(log, "\n"), "warning: the database cards.db differs") {
		t.Errorf("ignore: %v, %v", err, log)
	}
	// migrate: dodaje kolumnę, usunięcie zostaje w pliku napisanym od nowa
	p := &program.Program{Dir: dir}
	made, left, err := p.Migrate()
	if err != nil || made != 1 || len(left.Steps) != 1 || left.Steps[0].Class != "destructive" {
		t.Fatalf("migrate: %d, %+v, %v", made, left, err)
	}
	file, _ = os.ReadFile(migration)
	if !strings.Contains(string(file), ", 1 changes") || strings.Contains(string(file), "my note") {
		t.Errorf("the file after the migration:\n%s", file)
	}
	// wykonany plik zostaje w katalogu historii, z poprawką autora i z wynikiem w nagłówku
	history := func() []string {
		names, _ := filepath.Glob(filepath.Join(dir, program.MigrationsDir, "*_cards.db*.sql"))
		return names
	}
	if names := history(); len(names) != 1 {
		t.Fatalf("the kept files: %v", names)
	} else if kept, _ := os.ReadFile(names[0]); !strings.Contains(string(kept), "of 2 changes made\n") || !strings.Contains(string(kept), "my note") ||
		!strings.Contains(string(kept), "-- done: 20") {
		t.Errorf("the kept file:\n%s", kept)
	}
	// plik sprzed zmiany bazy jest nieaktualny i nic nie robi
	os.WriteFile(migration, []byte(edited), 0o644)
	if _, _, err := p.Migrate(); err == nil || !strings.Contains(err.Error(), "migration.stale") {
		t.Errorf("a stale file: %v", err)
	}
	os.WriteFile(migration, file, 0o644)
	// polecenie, które się nie udaje, niczego nie zmienia
	os.WriteFile(migration, []byte(string(file)+"ALTER TABLE \"Books\" ADD COLUMN \"Extra\" TEXT;\nALTER TABLE \"Nowhere\" ADD COLUMN \"X\" TEXT;\n"), 0o644)
	if _, _, err := p.Migrate(); err == nil || !strings.Contains(err.Error(), "migration.failed") {
		t.Errorf("a failing statement: %v", err)
	}
	// błąd polecenia spod nagłówka zmiany nazywa tę zmianę
	head := "-- change 1/1  id " + left.Steps[0].ID
	broken := strings.Replace(string(file), "\n-- ALTER TABLE \"Books\" DROP COLUMN \"Shelf\";", "\nALTER TABLE \"Books\" DROP COLUMN \"Nowhere\";", 1)
	os.WriteFile(migration, []byte(broken), 0o644)
	var failed *sqldb.Error
	if _, _, err := p.Migrate(); !errors.As(err, &failed) || failed.Step != left.Steps[0].ID || !strings.Contains(string(file), head) ||
		!strings.Contains(failed.Msg, "(column Shelf of Books is not in the schema) failed") {
		t.Errorf("a failing change: %v", err)
	}
	os.WriteFile(migration, file, 0o644)
	if _, left, err := p.Migrate(); err != nil || len(left.Steps) != 1 {
		t.Errorf("the failed file left a change behind: %+v, %v", left, err)
	}
	// plik nieaktualny, nieudany i taki, który niczego nie zmienił, nie zostawia śladu
	if names := history(); len(names) != 1 {
		t.Errorf("the kept files after runs that changed nothing: %v", names)
	}
	// odkomentowane usunięcie kolumny: baza zgadza się ze schematem, plik znika
	file, _ = os.ReadFile(migration)
	os.WriteFile(migration, []byte(strings.Replace(string(file), "\n-- ALTER TABLE", "\nALTER TABLE", 1)), 0o644)
	if made, left, err := p.Migrate(); err != nil || made != 1 || len(left.Steps) != 0 {
		t.Fatalf("the destructive change: %d, %+v, %v", made, left, err)
	}
	if _, err := os.Stat(migration); err == nil {
		t.Error("the file stayed after the last change")
	}
	if names := history(); len(names) != 2 {
		t.Errorf("the kept files after two migrations: %v", names)
	}
	if err := build(""); err != nil || len(log) != 0 {
		t.Errorf("after the migration: %v, %v", err, log)
	}
	// działający program (jak przy -watch): schemat zmieniony między budowami jest porównywany od nowa
	live := &program.Program{Dir: dir}
	if _, err := live.Build(); err != nil {
		t.Fatalf("the running program: %v", err)
	}
	os.WriteFile(schemaPath, text, 0o644)
	if _, err := live.Build(); !errors.As(err, &differs) {
		t.Errorf("a schema changed under a running program: %v", err)
	}
	os.WriteFile(schemaPath, []byte(changed), 0o644)
	if _, err := live.Build(); err != nil {
		t.Errorf("the schema changed back: %v", err)
	}
	live.Close()
	os.Remove(migration)
	// apply: powrót do starego schematu dodaje Shelf bez pytania, a usunięcia Pages nie robi i ostrzega
	os.WriteFile(schemaPath, text, 0o644)
	if err := build(program.SchemaApply); err != nil || !strings.Contains(strings.Join(log, "\n"), "made 1 of 2 changes") ||
		!strings.Contains(strings.Join(log, "\n"), "change.column-drop Books.Pages") {
		t.Errorf("apply: %v, %v", err, log)
	}
	if names := history(); len(names) != 3 {
		t.Errorf("the kept files after apply: %v", names)
	}
}
