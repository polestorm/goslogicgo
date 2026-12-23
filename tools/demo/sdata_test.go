package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/run"
	"github.com/polestorm/goslogicgo/sformbind"
	"github.com/polestorm/goslogicgo/syntax"
)

// TestExampleData pilnuje plików *.sdata.xml przykładów: dane okna do podglądu formularza w edytorze (sform,
// ADR 0061). Każdy plik musi dać się wczytać podglądem swojego formularza. Z SLOGIC_WRITE_SDATA=1 test pisze
// pliki od nowa: otwiera każde okno przykładu na świeżej bazie z seed.sql (okno rekordu na pierwszym wierszu
// tabeli) i zapisuje to, co maszyna wpisała w kontrolki i co podaje siatkom.
func TestExampleData(t *testing.T) {
	forms, err := filepath.Glob(filepath.Join("..", "..", "examples", "*", "*.sform.xml"))
	if err != nil || len(forms) == 0 {
		t.Fatalf("no forms: %v", err)
	}
	write := os.Getenv("SLOGIC_WRITE_SDATA") != ""
	apps := map[string]*app{}
	for _, file := range forms {
		dir, name := filepath.Dir(file), strings.TrimSuffix(filepath.Base(file), ".sform.xml")
		target := filepath.Join(dir, name+".sdata.xml")
		xml, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := sform.Parse(bytes.NewReader(xml))
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if parsed.Data() != nil { // wartości w samym formularzu (formfillfile sform): pliku obok nie ma
			if _, err := (sform.Preview{}).Run(parsed); err != nil {
				t.Errorf("%s does not fit its own data: %v", file, err)
			}
			continue
		}
		if write {
			a := apps[dir]
			if a == nil {
				a = loadDir(t, dir, "sdata-"+filepath.Base(dir))
				apps[dir] = a
			}
			data, err := windowData(a, dir, name)
			if err != nil {
				t.Errorf("%s: %v", file, err)
				continue
			}
			var out bytes.Buffer
			if _, err := data.WriteTo(&out); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(target, out.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		src, err := os.ReadFile(target)
		if err != nil {
			t.Errorf("%s has no data file: %v", file, err)
			continue
		}
		data, err := sform.ReadData(bytes.NewReader(src))
		if err != nil {
			t.Errorf("%s: %v", target, err)
			continue
		}
		if _, err := (sform.Preview{Data: data}).Run(parsed); err != nil {
			t.Errorf("%s does not fit its form: %v", target, err)
		}
	}
}

// windowData otwiera okno i zbiera jego wartości jako dokument danych.
func windowData(a *app, dir, name string) (*sform.Data, error) {
	loaded, _, err := check.Load(os.DirFS(dir), check.Options{Forms: sformbind.Read})
	if err != nil {
		return nil, err
	}
	var unit *check.Unit
	for _, u := range loaded.Units {
		if u.Form != nil && u.Name == name {
			unit = u
		}
	}
	if unit == nil {
		return nil, fmt.Errorf("no script for the form")
	}
	// okno rekordu otwiera się na pierwszym wierszu swojej tabeli
	var arg any
	for _, d := range unit.Tree.Decls {
		if f, ok := d.(*syntax.FormDecl); ok && f.Source != nil && f.Source.Table != nil && loaded.Schema != nil {
			if table := loaded.Schema.Table(f.Source.Table.Text); table != nil && len(table.PrimaryKey) == 1 {
				pk := table.PrimaryKey[0].Name.Text
				var key any
				if err := a.db.QueryRow(fmt.Sprintf(`select "%s" from "%s" order by 1 limit 1`, pk, table.Name.Text)).Scan(&key); err == nil {
					arg = []any{key}
				}
			}
		}
	}
	w, err := a.open(name, arg)
	if err != nil {
		return nil, err
	}
	w.in.Settle()
	data := &sform.Data{Form: unit.Form.Name, At: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)}
	for _, c := range unit.Form.Controls {
		kind := unit.Form.Kinds[c.Kind]
		value := w.props[strings.ToLower(c.Name+".value")]
		switch {
		case c.Kind == "grid":
			rows, _, err := w.in.Rows(c.Name, run.RowsQuery{Limit: 12})
			if err != nil {
				return nil, fmt.Errorf("%s: %w", c.Name, err)
			}
			v := sform.DataValue{Name: c.Name}
			for _, r := range rows {
				v.Rows = append(v.Rows, sform.DataValue{Fields: fields(c.Columns, r.Values)})
			}
			if len(v.Rows) > 0 {
				data.Values = append(data.Values, v)
			}
		case c.Kind == "lookup":
			if value == nil {
				continue
			}
			if chosen, ok := value.(run.Lookup); ok {
				data.Values = append(data.Values, sform.DataValue{Name: c.Name, Fields: fields(c.Columns, chosen.Values)})
				continue
			}
			found, err := w.in.Find(c.Name, "")
			if err != nil {
				return nil, fmt.Errorf("%s: %w", c.Name, err)
			}
			for _, f := range found {
				if f.Key == fmt.Sprint(value) {
					data.Values = append(data.Values, sform.DataValue{Name: c.Name, Fields: fields(c.Columns, f.Values)})
				}
			}
		case kind.Value:
			if text := dataText(value); text != "" {
				data.Values = append(data.Values, sform.DataValue{Name: c.Name, Text: text})
			}
		}
	}
	return data, nil
}

// fields zapisuje wartości kolumn wiersza; nazwy bez względu na wielkość liter.
func fields(columns []form.Control, values map[string]any) []sform.DataValue {
	lower := map[string]any{}
	for k, v := range values {
		lower[strings.ToLower(k)] = v
	}
	var out []sform.DataValue
	for _, col := range columns {
		value := lower[strings.ToLower(col.Name)]
		if chosen, ok := value.(run.Lookup); ok { // kolumna wyboru: pola wybranego zapisu
			if inner := fields(col.Columns, chosen.Values); len(inner) > 0 {
				out = append(out, sform.DataValue{Name: col.Name, Fields: inner})
			}
			continue
		}
		if text := dataText(value); text != "" {
			out = append(out, sform.DataValue{Name: col.Name, Text: text})
		}
	}
	return out
}

// dataText to zapis wartości w dokumencie danych: liczby z kropką, daty ISO, prawda jako true.
func dataText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case bool:
		if x {
			return "true"
		}
		return ""
	case time.Time:
		if x.Hour() == 0 && x.Minute() == 0 && x.Second() == 0 {
			return x.Format("2006-01-02")
		}
		return x.Format("2006-01-02T15:04:05")
	}
	return fmt.Sprint(v)
}
