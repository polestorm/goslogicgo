package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/sformbind"
	"github.com/polestorm/goslogicgo/syntax"
	"github.com/polestorm/goslogicgo/tools/demo/program"
)

// Okno bazy danych: plik schematu jako tabele do klikania, podgląd wierszy i okna tworzone z tabeli.

// databaseOf czyta z app.slogic, jak program nazywa plik bazy i plik schematu; puste, gdy program nie ma bazy.
func databaseOf(dir string) (file, schemaFile string) {
	src, err := os.ReadFile(filepath.Join(dir, appFile))
	if err != nil {
		return "", ""
	}
	tree, _ := syntax.Parse(src, syntax.Options{})
	if tree == nil {
		return "", ""
	}
	text := func(s *syntax.StringLit) string {
		out := ""
		if s != nil {
			for _, part := range s.Parts {
				out += part.Text
			}
		}
		return out
	}
	for _, d := range tree.Decls {
		if decl, ok := d.(*syntax.DatabaseDecl); ok {
			return filepath.Base(text(decl.Path)), filepath.Base(text(decl.Schema))
		}
	}
	return "", ""
}

// createDatabase daje programowi bazę SQLite: pusty plik schematu i wiersz database w app.slogic. Plik bazy
// powstaje dopiero przy pierwszym uruchomieniu programu albo podglądzie danych.
func createDatabase(dir string) error {
	if file, _ := databaseOf(dir); file != "" {
		return errors.New("program ma już bazę")
	}
	schemaPath := filepath.Join(dir, "schema.sql")
	if _, err := os.Stat(schemaPath); err != nil {
		if err := os.WriteFile(schemaPath, []byte("/* Baza programu. Tabele dopisuje edytor albo autor. */\n\nschema for sqlite;\n"), 0o644); err != nil {
			return err
		}
	}
	abs, _ := filepath.Abs(dir)
	name := strings.ToLower(filepath.Base(abs))
	if !plainName(name) {
		name = "program"
	}
	line := fmt.Sprintf("database \"%s.db\" schema \"schema.sql\";\n", name)
	appPath := filepath.Join(dir, appFile)
	app, err := os.ReadFile(appPath)
	if err != nil {
		return os.WriteFile(appPath, []byte("// Plik programu: baza i okno startowe.\n\n"+line), 0o644)
	}
	// wiersz bazy staje przed start, tak jak w przykładach; bez start na końcu pliku
	text := string(app)
	at := len(text)
	for offset, row := 0, ""; offset < len(text); offset += len(row) + 1 {
		row, _, _ = strings.Cut(text[offset:], "\n")
		if strings.HasPrefix(strings.TrimSpace(row), "start ") {
			at = offset
			break
		}
	}
	if at == len(text) && text != "" && !strings.HasSuffix(text, "\n") {
		line = "\n" + line
	} else if at < len(text) {
		line += "\n"
	}
	return save(dir, appFile, text[:at]+line+text[at:])
}

type schemaResponse struct {
	File     string       `json:"file"`     // nazwa pliku schematu; pusta, gdy program nie ma bazy
	Database string       `json:"database"` // nazwa pliku bazy
	Dialect  string       `json:"dialect"`
	Tables   []tableModel `json:"tables"`
	Problems []problem    `json:"problems"`
	Windows  []string     `json:"windows"` // okna, które już są w programie (małe litery)
}

// describeSchema czyta tekst schematu (z edytora albo z dysku) i zwraca jego tabele dla edytora tabel.
func (s *studio) describeSchema(text *string) schemaResponse {
	resp := schemaResponse{Tables: []tableModel{}, Problems: []problem{}, Windows: []string{}}
	resp.Database, resp.File = databaseOf(s.dir)
	if resp.File == "" {
		return resp
	}
	src := []byte{}
	if text != nil {
		src = []byte(*text)
	} else if onDisk, err := os.ReadFile(filepath.Join(s.dir, resp.File)); err == nil {
		src = onDisk
	}
	parsed, errs := schema.Parse(src, schema.Options{})
	resp.Dialect = parsed.Dialect
	for _, t := range parsed.Tables {
		resp.Tables = append(resp.Tables, modelOf(t))
	}
	for _, e := range errs {
		resp.Problems = append(resp.Problems, problem{resp.File, e.Pos.Line, e.Pos.Col, e.Code, e.Msg, false})
	}
	if files, err := list(s.dir); err == nil {
		for _, u := range files.Units {
			resp.Windows = append(resp.Windows, strings.ToLower(u.Name))
		}
	}
	return resp
}

func (s *studio) serveSchema(w http.ResponseWriter, r *http.Request) {
	var req struct{ Text *string }
	if r.Method == http.MethodPost && !readJSON(w, r, &req) {
		return
	}
	writeJSON(w, s.describeSchema(req.Text))
}

func (s *studio) serveCreateDatabase(w http.ResponseWriter, r *http.Request) {
	if err := createDatabase(s.dir); err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, map[string]bool{"created": true})
}

// serveTable zmienia w tekście schematu jedną tabelę: zapisuje ją od nowa, dopisuje nową albo usuwa.
func (s *studio) serveTable(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text     string
		Original string // nazwa tabeli przed zmianą; pusta dla nowej
		Table    *tableModel
	}
	if !readJSON(w, r, &req) {
		return
	}
	var c change
	switch {
	case req.Table == nil:
		found := false
		if c, found = dropTable(req.Text, req.Original); !found {
			fail(w, http.StatusBadRequest, fmt.Errorf("w pliku nie ma tabeli %s", req.Original))
			return
		}
	case strings.TrimSpace(req.Table.Name) == "" || len(req.Table.Columns) == 0:
		fail(w, http.StatusBadRequest, errors.New("tabela ma mieć nazwę i co najmniej jedną kolumnę"))
		return
	default:
		c = putTable(req.Text, req.Original, *req.Table)
	}
	writeJSON(w, map[string]any{"start": toUnits(req.Text, c.Start), "end": toUnits(req.Text, c.End), "text": c.Text})
}

// loaded sprawdza program z dysku; błędy programu zwraca jako jeden błąd, bo baza i okna z tabeli potrzebują
// poprawnego schematu.
func (s *studio) loaded() (*check.Loaded, error) {
	loaded, problems, err := check.Load(os.DirFS(s.dir), check.Options{Forms: sformbind.Read})
	if err != nil {
		return nil, err
	}
	for _, p := range problems {
		if !p.Warning && strings.HasSuffix(p.File, ".sql") {
			return nil, fmt.Errorf("plik schematu ma błędy: %s", p.String())
		}
	}
	if loaded.Schema == nil {
		return nil, errors.New("program nie ma bazy")
	}
	return loaded, nil
}

// maxRows ogranicza podgląd danych: to rzut oka na tabelę, nie przeglądarka bazy.
const maxRows = 200

type dataResponse struct {
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
	Total   int        `json:"total"`
	// Stale mówi, że plik bazy powstał przed ostatnią zmianą schematu: tabele w bazie mogą się różnić od pliku.
	Stale bool `json:"stale"`
}

// openDatabase otwiera plik bazy programu, tworząc go ze schematu i z seed.sql, gdy go nie ma.
func (s *studio) openDatabase() (*sql.DB, *check.Loaded, error) {
	loaded, err := s.loaded()
	if err != nil {
		return nil, nil, err
	}
	if loaded.Schema.Dialect != "sqlite" {
		return nil, nil, fmt.Errorf("podgląd danych działa dla SQLite, a schemat jest dla %s", loaded.Schema.Dialect)
	}
	db, err := program.Open(s.dir, loaded)
	return db, loaded, err
}

func (s *studio) serveData(w http.ResponseWriter, r *http.Request) {
	db, loaded, err := s.openDatabase()
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	defer db.Close()
	table := loaded.Schema.Table(r.URL.Query().Get("table"))
	if table == nil {
		fail(w, http.StatusNotFound, errors.New("schemat nie ma takiej tabeli"))
		return
	}
	// nazwa pochodzi ze schematu, nie z żądania, i stoi w cudzysłowie
	name := `"` + strings.ReplaceAll(table.Name.Text, `"`, `""`) + `"`
	resp := dataResponse{Columns: []string{}, Rows: [][]string{}}
	if err := db.QueryRow("select count(*) from " + name).Scan(&resp.Total); err != nil {
		fail(w, http.StatusConflict, fmt.Errorf("plik bazy nie ma jeszcze tej tabeli: zapisz schemat i załóż bazę od nowa (%v)", err))
		return
	}
	rows, err := db.Query(fmt.Sprintf("select * from %s limit %d", name, maxRows))
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	defer rows.Close()
	resp.Columns, _ = rows.Columns()
	for rows.Next() {
		values := make([]any, len(resp.Columns))
		targets := make([]any, len(values))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			fail(w, http.StatusConflict, err)
			return
		}
		row := make([]string, len(values))
		for i, v := range values {
			switch v := v.(type) {
			case nil:
				row[i] = "∅"
			case []byte:
				row[i] = string(v)
			case time.Time:
				row[i] = v.Format("2006-01-02 15:04:05")
			default:
				row[i] = fmt.Sprint(v)
			}
		}
		resp.Rows = append(resp.Rows, row)
	}
	file, schemaFile := databaseOf(s.dir)
	if dbInfo, err := os.Stat(filepath.Join(s.dir, file)); err == nil {
		if schemaInfo, err := os.Stat(filepath.Join(s.dir, schemaFile)); err == nil {
			resp.Stale = schemaInfo.ModTime().After(dbInfo.ModTime())
		}
	}
	writeJSON(w, resp)
}

// serveRebuild zakłada bazę od nowa ze schematu i z seed.sql. Dotychczasowy plik zostaje obok z dopiskiem
// daty, bo mogą w nim być dane wpisane przez autora; program działający w edytorze jest przedtem zatrzymywany.
func (s *studio) serveRebuild(w http.ResponseWriter, r *http.Request) {
	if _, err := s.loaded(); err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	file, _ := databaseOf(s.dir)
	s.runMu.Lock()
	if s.program != nil {
		s.program.Close()
		s.program, s.watcher = nil, nil
	}
	s.runMu.Unlock()
	path := filepath.Join(s.dir, file)
	kept := ""
	if _, err := os.Stat(path); err == nil {
		kept = file + "." + time.Now().Format("20060102-150405") + ".bak"
		if err := os.Rename(path, filepath.Join(s.dir, kept)); err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
	}
	db, _, err := s.openDatabase()
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	db.Close()
	writeJSON(w, map[string]string{"kept": kept})
}

// serveGenerate tworzy z tabeli okno listy i okno rekordu. Schemat czyta z dysku, więc strona najpierw zapisuje.
// Gdy program nie ma jeszcze okna startowego, zostaje nim nowa lista.
func (s *studio) serveGenerate(w http.ResponseWriter, r *http.Request) {
	var req struct{ Table string }
	if !readJSON(w, r, &req) {
		return
	}
	loaded, err := s.loaded()
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	table := loaded.Schema.Table(req.Table)
	if table == nil {
		fail(w, http.StatusNotFound, errors.New("schemat nie ma takiej tabeli"))
		return
	}
	made, err := windowsFor(loaded.Schema, table)
	if err == nil {
		err = writeNew(s.dir, made.Names, made.Texts)
	}
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	if app, readErr := os.ReadFile(filepath.Join(s.dir, appFile)); readErr == nil && !hasStart(string(app)) {
		listName, _ := windowNames(table.Name.Text)
		text := string(app)
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		if err := save(s.dir, appFile, text+"\nstart ["+listName+"];\n"); err != nil {
			fail(w, http.StatusInternalServerError, err)
			return
		}
	}
	writeJSON(w, map[string]any{"created": made.Names})
}

func hasStart(app string) bool {
	tree, _ := syntax.Parse([]byte(app), syntax.Options{})
	if tree == nil {
		return false
	}
	for _, d := range tree.Decls {
		if _, ok := d.(*syntax.StartDecl); ok {
			return true
		}
	}
	return false
}
