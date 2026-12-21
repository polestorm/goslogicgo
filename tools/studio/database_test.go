package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/sformbind"
)

var exampleNames = []string{"contacts", "products", "holidays", "issues", "login", "shop", "orders", "invoices"}

// REQ: STUDIO-012
func TestSchemaRoundTrip(t *testing.T) {
	// Każda tabela każdego przykładu, zapisana od nowa przez edytor, daje po odczytaniu tę samą tabelę.
	for _, example := range exampleNames {
		src, err := os.ReadFile(filepath.Join("..", "..", "examples", example, "schema.sql"))
		if err != nil {
			t.Fatal(err)
		}
		before, errs := schema.Parse(src, schema.Options{})
		if len(errs) > 0 {
			t.Fatalf("%s: %v", example, errs[0])
		}
		text := string(src)
		for _, table := range before.Tables {
			c := putTable(text, table.Name.Text, modelOf(table))
			text = text[:c.Start] + c.Text + text[c.End:]
		}
		after, errs := schema.Parse([]byte(text), schema.Options{})
		if len(errs) > 0 {
			t.Fatalf("%s: rewritten schema: %v\n%s", example, errs[0], text)
		}
		if len(after.Tables) != len(before.Tables) {
			t.Fatalf("%s: %d tables, want %d", example, len(after.Tables), len(before.Tables))
		}
		for i, table := range before.Tables {
			want, got := modelOf(table), modelOf(after.Tables[i])
			if a, b := renderTable(want), renderTable(got); a != b {
				t.Errorf("%s.%s changed:\n%s\n---\n%s", example, table.Name.Text, a, b)
			}
			for j := range want.Columns {
				if want.Columns[j] != got.Columns[j] {
					t.Errorf("%s.%s.%s: %+v, want %+v", example, table.Name.Text, want.Columns[j].Name, got.Columns[j], want.Columns[j])
				}
			}
		}
		// komentarz z początku pliku zostaje
		if lead := text[:strings.Index(text, "schema for")]; lead != string(src)[:strings.Index(string(src), "schema for")] {
			t.Errorf("%s: the leading comment changed", example)
		}
	}
}

// REQ: STUDIO-012
func TestTableEdits(t *testing.T) {
	text := "/* create table Fake (x int); */\nschema for sqlite;\n\n-- pierwsza; z komentarzem\ncreate table A (\n    Id int primary key auto\n);\n\ncreate table \"Order\" (\n    Id int primary key auto,\n    Note text default 'a;b'\n);\n"
	found := statements(text)
	if len(found) != 2 || found[0].Name != "A" || found[1].Name != "Order" || !strings.HasSuffix(text[found[1].Start:found[1].End], "'a;b'\n);") {
		t.Fatalf("statements: %+v", found)
	}
	// nowa tabela trafia na koniec, nazwa będąca słowem SQL dostaje cudzysłów, decimal dostaje precyzję
	m := tableModel{Name: "Group", Columns: []columnModel{
		{Name: "Id", Type: "int", Key: true, Auto: true},
		{Name: "Price", Type: "decimal", NotNull: true, Default: "0"},
		{Name: "AId", Type: "int", RefTable: "A", OnDelete: "cascade"},
		{Name: "Name", Type: "text", Size: "50", Unique: true},
	}}
	c := putTable(text, "", m)
	out := text[:c.Start] + c.Text + text[c.End:]
	want := "create table \"Group\" (\n    Id    int           primary key auto,\n    Price decimal(12,2) not null default 0,\n    AId   int           references A on delete cascade,\n    Name  varchar(50)   unique\n);\n"
	if !strings.HasSuffix(out, "\n\n"+want) || !strings.HasPrefix(out, text) {
		t.Errorf("appended:\n%s", out)
	}
	if _, errs := schema.Parse([]byte(out), schema.Options{}); len(errs) > 0 {
		t.Errorf("appended schema: %v", errs[0])
	}
	// klucz z dwóch kolumn to ograniczenie tabeli
	two := renderTable(tableModel{Name: "T", Columns: []columnModel{{Name: "A", Type: "int", Key: true}, {Name: "B", Type: "int", Key: true}}})
	if !strings.Contains(two, "    primary key (A, B)\n") || strings.Contains(two, "A int primary") {
		t.Errorf("composite key:\n%s", two)
	}
	// usunięcie zabiera polecenie i zostawia resztę
	d, ok := dropTable(text, "a")
	if out := text[:d.Start] + d.Text + text[d.End:]; !ok || strings.Contains(out, "create table A (") || !strings.Contains(out, "-- pierwsza; z komentarzem\ncreate table \"Order\"") {
		t.Errorf("dropped:\n%s", out)
	}
	if _, ok := dropTable(text, "Fake"); ok {
		t.Error("a table from a comment was found")
	}
}

// REQ: STUDIO-013
func TestGeneratedWindows(t *testing.T) {
	// Sam schemat każdego przykładu: okna z każdej tabeli z kluczem z jednej kolumny dają program bez błędów.
	made := 0
	for _, example := range exampleNames {
		s, dir := project(t, "")
		src, err := os.ReadFile(filepath.Join("..", "..", "examples", example, "schema.sql"))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, "schema.sql"), src, 0o644)
		os.WriteFile(filepath.Join(dir, "app.slogic"), []byte("database \"x.db\" schema \"schema.sql\";\n"), 0o644)
		for _, table := range s.describeSchema(nil).Tables {
			var out struct {
				Created []string
				Error   string
			}
			status := call(t, s, "POST", "/api/generate", map[string]string{"table": table.Name}, &out)
			if status != http.StatusOK {
				keys, others := 0, 0
				for _, c := range table.Columns {
					if c.Key {
						keys++
					} else {
						others++
					}
				}
				if keys == 1 && others > 0 {
					t.Errorf("%s.%s: %d %s", example, table.Name, status, out.Error)
				}
				continue
			}
			made++
			if len(out.Created) != 4 {
				t.Errorf("%s.%s: created %v", example, table.Name, out.Created)
			}
		}
		_, problems, err := check.Load(os.DirFS(dir), check.Options{Forms: sformbind.Read})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range problems {
			if !p.Warning {
				t.Errorf("%s: %s", example, p.String())
			}
		}
		app, _ := os.ReadFile(filepath.Join(dir, "app.slogic"))
		if strings.Count(string(app), "start [") != 1 {
			t.Errorf("%s: app.slogic:\n%s", example, app)
		}
	}
	if made < 15 {
		t.Errorf("only %d tables got windows", made)
	}
}

// REQ: STUDIO-013
func TestGeneratedContents(t *testing.T) {
	s, dir := project(t, "products")
	if status := call(t, s, "POST", "/api/generate", map[string]string{"table": "Products"}, nil); status != http.StatusBadRequest {
		// ProductsWindow już jest w przykładzie
		t.Errorf("status %d for windows that exist", status)
	}
	if _, err := os.Stat(filepath.Join(dir, "ProductForm.slogic.tmp")); err == nil {
		t.Error("leftovers")
	}
	os.Remove(filepath.Join(dir, "ProductsWindow.sform.xml"))
	os.Remove(filepath.Join(dir, "ProductsWindow.slogic"))
	os.Remove(filepath.Join(dir, "ProductForm.sform.xml"))
	os.Remove(filepath.Join(dir, "ProductForm.slogic"))
	if status := call(t, s, "POST", "/api/generate", map[string]string{"table": "Products"}, nil); status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	read := func(name string) string {
		text, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	list, script, record := read("ProductsWindow.sform.xml"), read("ProductsWindow.slogic"), read("ProductForm.sform.xml")
	for _, want := range []string{`<column field="Category" caption="Category"/>`, `<column field="Net" caption="Net" decimals="2"/>`, `<edit name="Search"`} {
		if !strings.Contains(list, want) {
			t.Errorf("list lacks %s:\n%s", want, list)
		}
	}
	for _, want := range []string{"join Categories r1 on r1.Id = t.CategoryId", "r1.Name as Category", "t.Code like '%' || [Search] || '%'", "open [ProductForm]($row.Id)"} {
		if !strings.Contains(script, want) {
			t.Errorf("script lacks %s:\n%s", want, script)
		}
	}
	for _, want := range []string{`<lookup name="CategoryId" caption="Category" required="true">`, `<number name="Stock" caption="Stock" required="true" decimals="0"/>`, `<date name="Withdrawn" caption="Withdrawn"/>`} {
		if !strings.Contains(record, want) {
			t.Errorf("record lacks %s:\n%s", want, record)
		}
	}
	if strings.Contains(record, `name="Id"`) {
		t.Error("the record window edits the key the database gives")
	}
}

// REQ: STUDIO-014
func TestNewDatabase(t *testing.T) {
	// Program bez bazy dostaje ją jednym poleceniem; pierwsza tabela, okna z niej i program działają.
	s, dir := project(t, "")
	if resp := s.describeSchema(nil); resp.File != "" {
		t.Fatalf("a schema in an empty directory: %+v", resp)
	}
	if status := call(t, s, "POST", "/api/database", nil, nil); status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	if status := call(t, s, "POST", "/api/database", nil, nil); status != http.StatusBadRequest {
		t.Errorf("a second database: status %d", status)
	}
	resp := s.describeSchema(nil)
	if resp.File != "schema.sql" || resp.Dialect != "sqlite" || len(resp.Problems) != 0 || !strings.HasSuffix(resp.Database, ".db") {
		t.Fatalf("after creation: %+v", resp)
	}
	text, _ := os.ReadFile(filepath.Join(dir, "schema.sql"))
	var changed struct {
		Start, End int
		Text       string
	}
	table := tableModel{Name: "Tasks", Columns: []columnModel{
		{Name: "Id", Type: "int", Key: true, Auto: true},
		{Name: "Title", Type: "text", NotNull: true},
		{Name: "Done", Type: "bool", NotNull: true, Default: "false"},
	}}
	if status := call(t, s, "POST", "/api/table", map[string]any{"text": string(text), "original": "", "table": table}, &changed); status != http.StatusOK {
		t.Fatalf("table: status %d", status)
	}
	next := string(text)[:changed.Start] + changed.Text + string(text)[changed.End:]
	if status := call(t, s, "POST", "/api/save", map[string]string{"name": "schema.sql", "text": next}, nil); status != http.StatusOK {
		t.Fatalf("save: status %d", status)
	}
	if status := call(t, s, "POST", "/api/generate", map[string]string{"table": "Tasks"}, nil); status != http.StatusOK {
		t.Fatalf("generate: status %d", status)
	}
	app, _ := os.ReadFile(filepath.Join(dir, "app.slogic"))
	if !strings.Contains(string(app), "schema \"schema.sql\";") || !strings.Contains(string(app), "start [TasksWindow];") {
		t.Errorf("app.slogic:\n%s", app)
	}
	// podgląd danych zakłada plik bazy ze schematu
	var data dataResponse
	if status := call(t, s, "GET", "/api/data?table=Tasks", nil, &data); status != http.StatusOK {
		t.Fatalf("data: status %d", status)
	}
	if strings.Join(data.Columns, ",") != "Id,Title,Done" || data.Total != 0 {
		t.Errorf("data: %+v", data)
	}
	if status := call(t, s, "GET", "/api/data?table=Nope%22;drop", nil, nil); status != http.StatusNotFound {
		t.Errorf("unknown table: status %d", status)
	}
	// program rusza
	if status := call(t, s, "GET", "/run/", nil, nil); status != http.StatusOK && status != http.StatusSeeOther && status != http.StatusFound {
		t.Errorf("run: status %d", status)
	}
}

// REQ: STUDIO-015
func TestDataAndRebuild(t *testing.T) {
	s, dir := project(t, "products")
	var data dataResponse
	if status := call(t, s, "GET", "/api/data?table=categories", nil, &data); status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	if data.Total == 0 || len(data.Rows) != data.Total || len(data.Columns) != 3 {
		t.Errorf("seeded rows: %+v", data)
	}
	// Schemat dostaje kolumnę: stara baza jej nie ma, przebudowa zakłada bazę od nowa i zostawia starą obok.
	path := filepath.Join(dir, "schema.sql")
	text, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte(strings.Replace(string(text), "Name text not null unique,", "Name text not null unique,\n    Note text,", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	var rebuilt struct{ Kept string }
	if status := call(t, s, "POST", "/api/rebuild", nil, &rebuilt); status != http.StatusOK {
		t.Fatalf("rebuild: status %d", status)
	}
	if _, err := os.Stat(filepath.Join(dir, rebuilt.Kept)); err != nil || !strings.HasSuffix(rebuilt.Kept, ".bak") {
		t.Errorf("the old database is not kept: %q %v", rebuilt.Kept, err)
	}
	if status := call(t, s, "GET", "/api/data?table=Categories", nil, &data); status != http.StatusOK || len(data.Columns) != 4 || data.Total == 0 {
		t.Errorf("after rebuild: %d %+v", status, data)
	}
}
