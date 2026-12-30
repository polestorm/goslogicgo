package sqlimport

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"

	ds "github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
)

// Convert reads a script. The dialect is one of Dialects or "" to detect it. The script is read by gosqldiffgo
// (package sqlread); this package turns what it read into slogic terms and says in Notes what it left out.
func Convert(src []byte, dialect string) *Result {
	// a file in another encoding: a character that cannot be read becomes the replacement character, not an error of the schema
	src = bytes.ToValidUTF8(src, []byte("\uFFFD"))
	dialect = strings.ToLower(dialect)
	if dialect == "" {
		dialect = Detect(src)
	}
	res := &Result{Dialect: dialect}
	r := &reader{res: res}
	engine, _ := ds.ParseEngine(dialect)
	read, err := sqlread.Read(src, sqlread.Options{Engine: engine})
	if err != nil {
		line := 0
		if e, ok := err.(*sqlread.Error); ok {
			line = e.Line
		}
		r.note(line, "", "", "the script cannot be read: %v", err)
	}
	if read == nil || read.Schema == nil {
		return res
	}
	res.Inserts = read.Data
	// the remarks of the reader about tables and columns pass one by one. Remarks about the whole script speak of the model of
	// gosqldiffgo (database, sequences, owners, options of tables), so they are replaced by a list of what a slogic schema
	// does not take: one remark per kind of object. One remark below speaks of the data.
	for _, n := range read.Notes {
		if n.Code == sqlread.NoteData || n.Code == sqlread.NoteAssumed || n.Code == sqlread.NoteSkipped && n.Table == "" {
			continue
		}
		res.Notes = append(res.Notes, Note{Line: n.Line, Table: n.Table, Column: n.Column, Text: n.Text})
	}
	skipped := map[string]int{}
	for _, sk := range read.Schema.Skipped {
		if sk.Kind != "sequence" && sk.Kind != "table" {
			skipped[sk.Kind]++
		}
	}
	var kinds []string
	for k := range skipped {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, k := range kinds {
		r.note(0, "", "", "skipped %d × create %s", skipped[k], k)
	}
	if res.Inserts > 0 {
		r.note(0, "", "", "data is not imported: %d insert statements skipped", res.Inserts)
	}
	for _, st := range read.Schema.Tables {
		r.table(st, dialect)
	}
	r.finish()
	return res
}

// typeWords splits the notation of an engine's type into words and the numbers in brackets: "numeric(12,2)" gives
// "numeric" and 12, 2, "timestamp(6) without time zone" gives "timestamp without time zone", and an array ends with "[]".
func typeWords(native string) (string, []int) {
	text := strings.ToLower(strings.TrimSpace(native))
	array := false
	for strings.HasSuffix(text, "]") {
		open := strings.LastIndexByte(text, '[')
		if open < 0 {
			break
		}
		text, array = strings.TrimSpace(text[:open]), true
	}
	var size []int
	if open := strings.IndexByte(text, '('); open >= 0 {
		if end := strings.LastIndexByte(text, ')'); end > open {
			for _, part := range strings.Split(text[open+1:end], ",") {
				if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil {
					size = append(size, n)
				}
			}
			text = text[:open] + " " + text[end+1:]
		}
	}
	text = strings.Join(strings.Fields(text), " ")
	if strings.HasPrefix(text, "blob sub_type text") {
		text = "text" // the notation of text in some scripts: BLOB SUB_TYPE TEXT
	}
	if array {
		text += "[]"
	}
	return text, size
}

// neutral returns the notation of the type for a column without the notation of an engine (a schema built in code)
func neutral(t ds.Type) string {
	switch t.Kind {
	case ds.Text:
		if t.Length > 0 {
			return fmt.Sprintf("varchar(%d)", t.Length)
		}
		return "text"
	case ds.Integer:
		return "bigint"
	case ds.Decimal:
		if t.Precision > 0 {
			return fmt.Sprintf("numeric(%d,%d)", t.Precision, t.Scale)
		}
		return "numeric"
	case ds.Float:
		return "double precision"
	case ds.Boolean:
		return "boolean"
	case ds.Date:
		return "date"
	case ds.DateTime:
		return "timestamp"
	case ds.Time:
		return "time"
	case ds.Binary:
		return "blob"
	}
	return ""
}

// table translates a table read by gosqldiffgo into a table in slogic terms
func (r *reader) table(st *ds.Table, dialect string) {
	t := &Table{Source: st.Name}
	r.res.Tables = append(r.res.Tables, t)
	for _, sc := range st.Columns {
		c := &Column{Source: sc.Name, NotNull: sc.NotNull, serial: sc.Auto}
		native := sc.Type.Native
		if native == "" && sc.Type.Kind != ds.Other {
			native = neutral(sc.Type)
		}
		typ, size := typeWords(native)
		if !r.mapType(t, c, typ, size) {
			continue
		}
		if sc.Generated {
			r.note(0, t.Source, c.Source, "a computed column becomes an ordinary one")
		}
		if sc.Default != nil {
			r.defaultValue(t, c, sc.Default)
		}
		t.Columns = append(t.Columns, c)
	}
	if st.PrimaryKey != nil {
		t.Key = append(t.Key, st.PrimaryKey.Columns...)
	}
	for _, u := range st.Uniques {
		present := true
		for _, name := range u.Columns {
			present = present && t.column(name) != nil
		}
		switch {
		case !present:
			r.note(0, t.Source, "", "the unique constraint on %s is skipped: a column is not in the schema", strings.Join(u.Columns, ", "))
		case len(u.Columns) == 1:
			t.column(u.Columns[0]).Unique = true
		default:
			t.Unique = append(t.Unique, u.Columns)
		}
	}
	for _, fk := range st.ForeignKeys {
		if len(fk.Columns) != 1 {
			r.note(0, t.Source, "", "a foreign key of several columns (%s) is skipped", strings.Join(fk.Columns, ", "))
			continue
		}
		c := t.column(fk.Columns[0])
		if c == nil {
			continue
		}
		c.RefTable, c.OnDelete = fk.RefTable, fk.OnDelete
		if c.OnDelete == "set default" || c.OnDelete == "no action" {
			c.OnDelete = ""
		}
		if len(fk.RefColumns) == 1 {
			c.RefCol = fk.RefColumns[0]
		}
	}
	for _, ck := range st.Checks {
		cond := scan(ck.Expr, dialect)
		if len(cond) == 0 {
			continue
		}
		toks := cond[0]
		for len(toks) >= 2 && toks[0].kind == 'p' && toks[0].text == "(" && closes(toks) {
			toks = toks[1 : len(toks)-1]
		}
		t.checks = append(t.checks, rawCheck{name: ck.Name, cond: toks})
	}
	for _, ix := range st.Indexes {
		switch {
		case ix.Using != "":
			r.note(0, t.Source, "", "the index %s is skipped: slogic has no %s indexes", ix.Name, ix.Using)
		case ix.Expr != "":
			r.note(0, t.Source, "", "the index %s is on an expression; it is skipped", ix.Name)
		case ix.Extra != "":
			r.note(0, t.Source, "", "the index %s has a condition (where); it is skipped", ix.Name)
		default:
			r.res.Indexes = append(r.res.Indexes, &Index{Name: ix.Name, Table: st.Name, Columns: ix.Columns, Unique: ix.Unique})
		}
	}
}

// closes says whether the bracket opened at the beginning closes only at the end, so it covers the whole
func closes(toks []token) bool {
	depth := 0
	for i, tk := range toks {
		if tk.kind != 'p' {
			continue
		}
		switch tk.text {
		case "(":
			depth++
		case ")":
			depth--
			if depth == 0 {
				return i == len(toks)-1
			}
		}
	}
	return false
}

// plainNumber writes an SQL number the way the schema file reads it: "0." gives "0", ".5" gives "0.5", "+1" gives "1".
// It does not accept a number written in another way (1e3, 0x1F).
func plainNumber(text string) (string, bool) {
	sign := ""
	if rest, ok := strings.CutPrefix(text, "-"); ok {
		sign, text = "-", rest
	} else {
		text = strings.TrimPrefix(text, "+")
	}
	whole, places, _ := strings.Cut(text, ".")
	if whole+places == "" || strings.Trim(whole+places, "0123456789") != "" {
		return "", false
	}
	if whole == "" {
		whole = "0"
	}
	if places != "" {
		places = "." + places
	}
	return sign + whole + places, true
}

// defaultValue writes a default value the way a slogic schema file accepts it; it skips others with a remark
func (r *reader) defaultValue(t *Table, c *Column, d *ds.Default) {
	// the reader returns ".5" as an expression, so its notation decides whether it is a number
	number, plain := plainNumber(d.Text)
	numeric := plain && d.Kind != ds.DefaultText
	switch {
	case d.Kind == ds.DefaultNumber && !plain:
		r.note(0, t.Source, c.Source, "the default value %s is skipped: the schema file takes only plain numbers, as 12 or -0.5", d.Text)
	case d.Kind == ds.DefaultText && strings.Contains(d.Text, "\n"):
		// a text in the schema file fits in one line
		r.note(0, t.Source, c.Source, "the default value %q is skipped: a text in the schema file cannot hold a line break", d.Text)
	case numeric && c.Type == "bool":
		zero := strings.Trim(number, "0.-") == ""
		c.Default = map[bool]string{true: "false", false: "true"}[zero]
	case numeric:
		c.Default = number
	case d.Kind == ds.DefaultText && c.Type == "bool":
		switch strings.ToLower(d.Text) {
		case "1", "t", "true", "y", "yes":
			c.Default = "true"
		case "0", "f", "false", "n", "no":
			c.Default = "false"
		default:
			c.Default = "'" + strings.ReplaceAll(d.Text, "'", "''") + "'"
		}
	case d.Kind == ds.DefaultText:
		c.Default = "'" + strings.ReplaceAll(d.Text, "'", "''") + "'"
	case d.Kind == ds.DefaultBool && c.Type == "bool":
		c.Default = strings.ToLower(d.Text)
	case d.Kind == ds.DefaultNow && c.Type == "datetime":
		c.Default = "current_timestamp"
	case (d.Kind == ds.DefaultNow || d.Kind == ds.DefaultToday) && c.Type == "date":
		c.Default = "current_date"
	default:
		text := d.Text
		if text == "" {
			text = d.Kind
		}
		r.note(0, t.Source, c.Source, "the default value %s is skipped", text)
	}
}
