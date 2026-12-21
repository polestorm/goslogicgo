package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/polestorm/goslogicgo/schema"
)

// Edytor tabel działa jak lista właściwości formularza: zmienia tekst pliku schematu, ale tylko jedno polecenie
// create table naraz. Reszta pliku (komentarze, inne tabele, kolejność) zostaje, jak była.

// columnModel to kolumna tak, jak pokazuje ją edytor tabel.
type columnModel struct {
	Name      string `json:"name"`
	Type      string `json:"type"` // text, int, decimal, bool, date, datetime
	Size      string `json:"size"` // "200" dla tekstu z limitem, "12,2" dla decimal
	NotNull   bool   `json:"notNull"`
	Unique    bool   `json:"unique"`
	Key       bool   `json:"key"`
	Auto      bool   `json:"auto"`
	Default   string `json:"default"`  // tak, jak stoi w pliku: 0, 'tekst', true, current_date
	RefTable  string `json:"refTable"` // klucz obcy: tabela, na którą wskazuje kolumna
	RefColumn string `json:"refColumn"`
	OnDelete  string `json:"onDelete"`
	Native    string `json:"native"`
}

// tableModel to tabela w edytorze. Unique trzyma ograniczenia unique (a, b) tabeli, których edytor nie zmienia,
// ale przepisuje.
type tableModel struct {
	Name    string        `json:"name"`
	Columns []columnModel `json:"columns"`
	Unique  [][]string    `json:"unique,omitempty"`
}

func modelOf(t *schema.Table) tableModel {
	m := tableModel{Name: t.Name.Text, Columns: []columnModel{}}
	for _, c := range t.Columns {
		col := columnModel{Name: c.Name.Text, Type: c.Type.Kind.String(), NotNull: c.NotNull, Unique: c.Unique,
			Key: c.PrimaryKey, Auto: c.Auto, Native: c.Native}
		switch {
		case c.Type.Kind == schema.Decimal:
			col.Size = strconv.Itoa(c.Type.Precision) + "," + strconv.Itoa(c.Type.Scale)
		case c.Type.Kind == schema.Text && c.Type.MaxLength > 0:
			col.Size = strconv.Itoa(c.Type.MaxLength)
		}
		if d := c.Default; d != nil {
			if col.Default = d.Text; d.Kind == "text" {
				col.Default = "'" + strings.ReplaceAll(d.Text, "'", "''") + "'"
			}
		}
		if r := c.References; r != nil {
			col.RefTable, col.RefColumn, col.OnDelete = r.Table.Text, r.Column.Text, r.OnDelete
		}
		m.Columns = append(m.Columns, col)
	}
	for _, u := range t.Unique {
		var names []string
		for _, c := range u {
			names = append(names, c.Name.Text)
		}
		m.Unique = append(m.Unique, names)
	}
	return m
}

// plainName mówi, czy nazwę da się zapisać bez cudzysłowu; pozostałe (słowa SQL, znaki spoza liter) stoją w nim.
func plainName(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		letter := r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		if !letter && (i == 0 || r < '0' || r > '9') {
			return false
		}
	}
	return !reservedSQL[strings.ToLower(name)]
}

// reservedSQL: słowa, przy których zapis bez cudzysłowu myli czytelnika albo parser; lista jest ostrożna,
// bo zbędny cudzysłów niczego nie psuje.
var reservedSQL = map[string]bool{"order": true, "group": true, "table": true, "select": true, "from": true,
	"where": true, "user": true, "key": true, "index": true, "primary": true, "unique": true, "default": true,
	"references": true, "create": true, "not": true, "null": true, "date": true, "text": true, "int": true,
	"decimal": true, "bool": true, "datetime": true, "auto": true, "native": true, "schema": true, "check": true,
	"join": true, "on": true, "as": true, "by": true, "left": true, "inner": true, "outer": true, "having": true,
	"limit": true, "offset": true, "and": true, "or": true, "like": true, "in": true, "is": true, "between": true,
	"insert": true, "update": true, "delete": true, "set": true, "values": true, "into": true, "distinct": true,
	"asc": true, "desc": true, "union": true, "all": true, "case": true, "when": true, "then": true, "else": true,
	"end": true, "exists": true, "true": true, "false": true, "foreign": true, "constraint": true, "cascade": true}

func quoted(name string) string {
	if plainName(name) {
		return name
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// typeText zapisuje typ kolumny; pusty albo zły rozmiar daje typ bez rozmiaru, a decimal dostaje (12,2), bo
// plik wymaga przy nim precyzji.
func typeText(c columnModel) string {
	size := strings.ReplaceAll(c.Size, " ", "")
	switch c.Type {
	case "text":
		if n, err := strconv.Atoi(size); err == nil && n > 0 {
			return "varchar(" + strconv.Itoa(n) + ")"
		}
		return "text"
	case "decimal":
		p, s, _ := strings.Cut(size, ",")
		precision, err1 := strconv.Atoi(p)
		scale, err2 := strconv.Atoi(s)
		if err1 != nil || precision <= 0 {
			precision, scale = 12, 2
		} else if err2 != nil || scale < 0 || scale > precision {
			scale = 0
		}
		return fmt.Sprintf("decimal(%d,%d)", precision, scale)
	case "int", "bool", "date", "datetime":
		return c.Type
	}
	return "text"
}

// renderTable zapisuje tabelę jako polecenie create table w układzie przykładów: kolumny nazw i typów
// wyrównane, jedno ograniczenie po drugim w stałej kolejności. Klucz z kilku kolumn staje się ograniczeniem
// tabeli.
func renderTable(m tableModel) string {
	var keys []string
	for _, c := range m.Columns {
		if c.Key {
			keys = append(keys, quoted(c.Name))
		}
	}
	nameWidth, typeWidth := 0, 0
	for _, c := range m.Columns {
		nameWidth = max(nameWidth, len([]rune(quoted(c.Name))))
		typeWidth = max(typeWidth, len(typeText(c)))
	}
	var lines []string
	for _, c := range m.Columns {
		var parts []string
		if c.Key && len(keys) == 1 {
			parts = append(parts, "primary key")
			if c.Auto && c.Type == "int" {
				parts = append(parts, "auto")
			}
		} else if c.NotNull && !c.Key {
			parts = append(parts, "not null")
		}
		if c.Unique && !(c.Key && len(keys) == 1) {
			parts = append(parts, "unique")
		}
		if d := strings.TrimSpace(c.Default); d != "" {
			parts = append(parts, "default "+d)
		}
		if c.RefTable != "" {
			ref := "references " + quoted(c.RefTable)
			if c.RefColumn != "" {
				ref += " (" + quoted(c.RefColumn) + ")"
			}
			if c.OnDelete != "" {
				ref += " on delete " + c.OnDelete
			}
			parts = append(parts, ref)
		}
		if n := strings.TrimSpace(c.Native); n != "" {
			parts = append(parts, "native "+n)
		}
		name, typ := quoted(c.Name), typeText(c)
		line := "    " + name + strings.Repeat(" ", nameWidth-len([]rune(name))+1) + typ
		if len(parts) > 0 {
			line += strings.Repeat(" ", typeWidth-len(typ)+1) + strings.Join(parts, " ")
		}
		lines = append(lines, line)
	}
	if len(keys) > 1 {
		lines = append(lines, "    primary key ("+strings.Join(keys, ", ")+")")
	}
	for _, u := range m.Unique {
		var names []string
		for _, n := range u {
			names = append(names, quoted(n))
		}
		lines = append(lines, "    unique ("+strings.Join(names, ", ")+")")
	}
	return "create table " + quoted(m.Name) + " (\n" + strings.Join(lines, ",\n") + "\n);"
}

// statement to jedno polecenie create table w tekście pliku: nazwa tabeli i zakres od słowa create do średnika.
type statement struct {
	Name       string
	Start, End int
}

// statements szuka poleceń create table w tekście. Komentarze i napisy pomija, więc średnik albo słowo create
// w komentarzu niczego nie zaczyna ani nie kończy.
func statements(text string) []statement {
	var out []statement
	var current *statement
	word := func(i int) (string, int) {
		j := i
		for j < len(text) && (text[j] == '_' || text[j] >= '0' && text[j] <= '9' || text[j] >= 'a' && text[j] <= 'z' || text[j] >= 'A' && text[j] <= 'Z' || text[j] >= 0x80) {
			j++
		}
		return text[i:j], j
	}
	skipSpace := func(i int) int {
		for i < len(text) && space(text[i]) {
			i++
		}
		return i
	}
	for i := 0; i < len(text); {
		switch {
		case strings.HasPrefix(text[i:], "/*"):
			end := strings.Index(text[i+2:], "*/")
			if end < 0 {
				return out
			}
			i += end + 4
		case strings.HasPrefix(text[i:], "--"), strings.HasPrefix(text[i:], "//"):
			end := strings.IndexByte(text[i:], '\n')
			if end < 0 {
				return out
			}
			i += end + 1
		case text[i] == '\'' || text[i] == '"':
			end := strings.IndexByte(text[i+1:], text[i])
			if end < 0 {
				return out
			}
			i += end + 2
		case text[i] == ';':
			i++
			if current != nil {
				current.End = i
				out = append(out, *current)
				current = nil
			}
		default:
			w, next := word(i)
			if w == "" {
				i++
				continue
			}
			if current == nil && strings.EqualFold(w, "create") {
				tableWord, afterTable := word(skipSpace(next))
				if strings.EqualFold(tableWord, "table") {
					at := skipSpace(afterTable)
					name := ""
					if at < len(text) && text[at] == '"' {
						if end := strings.IndexByte(text[at+1:], '"'); end >= 0 {
							name = text[at+1 : at+1+end]
						}
					} else {
						name, _ = word(at)
					}
					current = &statement{Name: name, Start: i}
				}
			}
			i = next
		}
	}
	return out
}

// change to zmiana tekstu pliku schematu: zakres do zastąpienia i nowy tekst (pozycje w bajtach).
type change struct {
	Start, End int
	Text       string
}

// putTable zastępuje polecenie tabeli o nazwie original nowym zapisem; pusta nazwa albo nieznana tabela
// dopisuje polecenie na końcu pliku.
func putTable(text, original string, m tableModel) change {
	rendered := renderTable(m)
	for _, s := range statements(text) {
		if original != "" && strings.EqualFold(s.Name, original) {
			return change{s.Start, s.End, rendered}
		}
	}
	lead := "\n\n"
	switch {
	case text == "", strings.HasSuffix(text, "\n\n"):
		lead = ""
	case strings.HasSuffix(text, "\n"):
		lead = "\n"
	}
	return change{len(text), len(text), lead + rendered + "\n"}
}

// dropTable usuwa polecenie tabeli razem z pustymi wierszami po nim; druga wartość mówi, czy tabela była.
func dropTable(text, name string) (change, bool) {
	for _, s := range statements(text) {
		if strings.EqualFold(s.Name, name) {
			end := s.End
			for end < len(text) && (text[end] == '\n' || text[end] == '\r') {
				end++
			}
			return change{s.Start, end, ""}, true
		}
	}
	return change{}, false
}
