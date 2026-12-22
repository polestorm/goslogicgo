package sqlimport

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/polestorm/goslogicgo/schema"
)

// finish nadaje nazwy slogic, ustala klucze nadawane przez bazę i odrzuca to, czego schemat nie przyjmie.
func (r *reader) finish() {
	res := r.res
	// tabela bez własnych kolumn (partycja, inherits) nie jest tabelą schematu
	kept := res.Tables[:0]
	for _, t := range res.Tables {
		if len(t.Columns) == 0 {
			r.note(t.line, t.Source, "", "the table has no columns of its own (a partition or an inherited table); it is skipped")
			delete(r.byName, strings.ToLower(t.Source))
			continue
		}
		kept = append(kept, t)
	}
	res.Tables = kept
	used := map[string]bool{}
	tables, columns := 0, 0
	for _, t := range res.Tables {
		t.Name = unique(pascal(t.Source), used)
		if t.Name != t.Source {
			tables++
		}
		cols := map[string]bool{}
		renamed := 0
		for _, c := range t.Columns {
			c.Name = unique(pascal(c.Source), cols)
			if c.Name != c.Source {
				renamed++
			}
		}
		columns += renamed
		// klucz: kolumny muszą istnieć (kolumna binarna mogła wypaść)
		var key []string
		for _, name := range t.Key {
			if c := t.column(name); c != nil {
				key = append(key, c.Source)
				c.NotNull = true
			} else {
				key = nil
				break
			}
		}
		t.Key = key
		if len(t.Key) == 0 {
			r.note(t.line, t.Source, "", "the table has no primary key; the editor cannot make a record window for it")
		}
		for _, c := range t.Columns {
			single := len(t.Key) == 1 && strings.EqualFold(t.Key[0], c.Source)
			// klucz INTEGER w SQLite jest numerem wiersza, który nadaje baza
			if single && c.Type == "int" && (c.serial || res.Dialect == "sqlite" && c.integer) {
				c.Auto = true
				c.Default = ""
			} else if c.serial {
				r.note(c.line, t.Source, c.Source, "the column is numbered by the database, but it is not the whole primary key; it becomes an ordinary column")
			}
			if single {
				c.Unique = false
			}
		}
	}
	// check: warunek przepisany na nazwy slogic zostaje, gdy plik schematu go przyjmuje (porównania, in, between,
	// is null, and, or, not); warunek z funkcją, arytmetyką albo rzutowaniem jest pomijany z uwagą
	for _, t := range res.Tables {
		for _, raw := range t.checks {
			text := "check (" + t.condition(raw.cond) + ")"
			probe := "schema for sqlite;\ncreate table T (\n"
			for _, c := range t.Columns {
				probe += "    " + quoted(c.Name) + " " + c.Type + ",\n"
			}
			if _, problems := schema.Parse([]byte(probe+"    "+text+"\n);\n"), schema.Options{}); len(problems) > 0 {
				r.note(raw.line, t.Source, "", "the check %s is skipped: the schema file takes only simple conditions", strings.TrimSpace(raw.name+" ("+words(raw.cond)+")"))
				continue
			}
			if raw.name != "" {
				text = "constraint " + quoted(unique(pascal(raw.name), used)) + " " + text
			}
			t.Checks = append(t.Checks, text)
		}
	}
	// indeksy: tabela i kolumny muszą być w schemacie; indeks na samym kluczu głównym niczego nie dodaje
	kept2 := res.Indexes[:0]
	for _, ix := range res.Indexes {
		t := r.byName[strings.ToLower(ix.Table)]
		ok := t != nil
		for _, name := range ix.Columns {
			ok = ok && t.column(name) != nil
		}
		if !ok {
			r.note(ix.line, ix.Table, "", "the index %s is skipped: its table or a column is not in the schema", ix.Name)
			continue
		}
		ix.Name = unique(pascal(ix.Name), used)
		kept2 = append(kept2, ix)
	}
	res.Indexes = kept2
	if tables+columns > 0 {
		r.note(0, "", "", "%d tables and %d columns are renamed to the form of slogic names (film_actor becomes FilmActor, first_name becomes FirstName)", tables, columns)
	}
	for _, t := range res.Tables {
		for _, c := range t.Columns {
			if c.RefTable == "" {
				continue
			}
			target := r.byName[strings.ToLower(c.RefTable)]
			switch {
			case target == nil:
				r.note(c.line, t.Source, c.Source, "the foreign key points to the table %s, which the script does not create; it is skipped", c.RefTable)
				c.RefTable = ""
			case len(target.Key) != 1 || c.RefCol != "" && !strings.EqualFold(target.Key[0], c.RefCol):
				r.note(c.line, t.Source, c.Source, "the foreign key does not point to the single-column primary key of %s; it is skipped", c.RefTable)
				c.RefTable = ""
			case c.OnDelete == "set null" && c.NotNull:
				c.OnDelete = ""
			}
		}
	}
}

// pascal zamienia nazwę na zapis, który przyjmują slogic i sform: litery i cyfry, od wielkiej litery.
// Nazwa, która już tak wygląda, zostaje.
func pascal(name string) string {
	plain := name != ""
	for i, r := range name {
		ok := r >= 'A' && r <= 'Z' || i > 0 && (r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
		plain = plain && ok
	}
	if plain {
		return name
	}
	var b strings.Builder
	upper := true
	allUpper := strings.ToUpper(name) == name
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z':
			if upper {
				b.WriteRune(unicode.ToUpper(r))
			} else if allUpper {
				b.WriteRune(unicode.ToLower(r))
			} else {
				b.WriteRune(r)
			}
			upper = false
		case r >= '0' && r <= '9':
			if b.Len() == 0 {
				b.WriteString("N")
			}
			b.WriteRune(r)
			upper = true
		default:
			upper = true // znak rozdzielający: następna litera wielka
		}
	}
	if b.Len() == 0 {
		return "Name"
	}
	return b.String()
}

func unique(name string, used map[string]bool) string {
	out := name
	for n := 2; used[strings.ToLower(out)]; n++ {
		out = fmt.Sprintf("%s%d", name, n)
	}
	used[strings.ToLower(out)] = true
	return out
}

// reserved: nazwy, które w pliku schematu trzeba wziąć w cudzysłów (słowa SQL i słowa pliku schematu).
var reserved = map[string]bool{}

func init() {
	for _, w := range strings.Fields("order group table select from where user key index primary unique default references " +
		"create not null date text int decimal bool datetime auto native schema check join on as by left inner outer " +
		"having limit offset and or like in is between insert update delete set values into distinct asc desc union " +
		"all case when then else end exists true false foreign constraint cascade for integer varchar numeric boolean timestamp") {
		reserved[w] = true
	}
}

func quoted(name string) string {
	if reserved[strings.ToLower(name)] {
		return `"` + name + `"`
	}
	return name
}

// Schema writes the tables as a slogic schema file for the given engine (one of the engines of slogic).
func (res *Result) Schema(engine, origin string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "/* The database of the program. Imported from %s", origin)
	if res.Dialect != "" {
		fmt.Fprintf(&b, " (%s)", res.Dialect)
	}
	b.WriteString("; change it freely. */\n\n")
	fmt.Fprintf(&b, "schema for %s;\n", engine)
	byName := map[string]*Table{}
	for _, t := range res.Tables {
		byName[strings.ToLower(t.Source)] = t
	}
	for _, t := range res.Tables {
		if len(t.Columns) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\ncreate table %s (\n", quoted(t.Name))
		width := 0
		for _, c := range t.Columns {
			width = max(width, len(quoted(c.Name)))
		}
		var lines []string
		for _, c := range t.Columns {
			line := fmt.Sprintf("    %-*s %s", width, quoted(c.Name), c.Type)
			single := len(t.Key) == 1 && strings.EqualFold(t.Key[0], c.Source)
			switch {
			case single && c.Auto:
				line += " primary key auto"
			case single:
				line += " primary key"
			case c.NotNull:
				line += " not null"
			}
			if c.Unique {
				line += " unique"
			}
			if c.Default != "" {
				line += " default " + c.Default
			}
			if c.RefTable != "" {
				target := byName[strings.ToLower(c.RefTable)]
				line += " references " + quoted(target.Name)
				if c.OnDelete != "" {
					line += " on delete " + c.OnDelete
				}
			}
			lines = append(lines, line)
		}
		list := func(sources []string) string {
			var out []string
			for _, s := range sources {
				if c := t.column(s); c != nil {
					out = append(out, quoted(c.Name))
				}
			}
			return strings.Join(out, ", ")
		}
		if len(t.Key) > 1 {
			lines = append(lines, "    primary key ("+list(t.Key)+")")
		}
		for _, u := range t.Unique {
			if text := list(u); text != "" && len(strings.Split(text, ", ")) == len(u) {
				lines = append(lines, "    unique ("+text+")")
			}
		}
		for _, check := range t.Checks {
			lines = append(lines, "    "+check)
		}
		b.WriteString(strings.Join(lines, ",\n") + "\n);\n")
	}
	if len(res.Indexes) > 0 {
		b.WriteString("\n")
	}
	for _, ix := range res.Indexes {
		t := byName[strings.ToLower(ix.Table)]
		var cols []string
		for _, name := range ix.Columns {
			cols = append(cols, quoted(t.column(name).Name))
		}
		kind := "index"
		if ix.Unique {
			kind = "unique index"
		}
		fmt.Fprintf(&b, "create %s %s on %s (%s);\n", kind, quoted(ix.Name), quoted(t.Name), strings.Join(cols, ", "))
	}
	return b.String()
}

// condition zapisuje tokeny warunku check z nazwami kolumn w zapisie slogic.
func (t *Table) condition(toks []token) string {
	var b strings.Builder
	for i, tk := range toks {
		text := tk.text
		switch tk.kind {
		case 's':
			text = "'" + strings.ReplaceAll(tk.text, "'", "''") + "'"
		case 'q':
			text = `"` + tk.text + `"`
			if c := t.column(tk.text); c != nil {
				text = quoted(c.Name)
			}
		case 'w':
			if c := t.column(tk.text); c != nil && !(i+1 < len(toks) && toks[i+1].kind == 'p' && toks[i+1].text == "(") {
				text = quoted(c.Name)
			} else {
				text = strings.ToLower(tk.text)
			}
		}
		last := b.String()
		joined := (text == "=" || text == ">") && (strings.HasSuffix(last, "<") || strings.HasSuffix(last, ">") || strings.HasSuffix(last, "!"))
		if b.Len() > 0 && text != ")" && text != "," && !strings.HasSuffix(last, "(") && !joined {
			b.WriteByte(' ')
		}
		b.WriteString(text)
	}
	return b.String()
}

func words(toks []token) string {
	var out []string
	for _, tk := range toks {
		out = append(out, tk.text)
	}
	return strings.Join(out, " ")
}

// Relation is a foreign key of the script in slogic names: the rows of Child belong to a record of Parent.
type Relation struct {
	Child, Column, Parent string
}

// Relations lists the foreign keys that point to another table, in the order of the script.
func (res *Result) Relations() []Relation {
	bySource := map[string]*Table{}
	for _, t := range res.Tables {
		bySource[strings.ToLower(t.Source)] = t
	}
	var out []Relation
	for _, t := range res.Tables {
		for _, c := range t.Columns {
			if target := bySource[strings.ToLower(c.RefTable)]; c.RefTable != "" && target != nil && target != t {
				out = append(out, Relation{Child: t.Name, Column: c.Name, Parent: target.Name})
			}
		}
	}
	return out
}

// Only keeps the tables with the given slogic names. A foreign key that points to a table left out becomes an
// ordinary column, with a note.
func (res *Result) Only(names []string) {
	keep := map[string]bool{}
	for _, n := range names {
		keep[n] = true
	}
	gone := map[string]bool{}
	kept := res.Tables[:0:0]
	for _, t := range res.Tables {
		if keep[t.Name] {
			kept = append(kept, t)
		} else {
			gone[strings.ToLower(t.Source)] = true
		}
	}
	res.Tables = kept
	for _, t := range res.Tables {
		for _, c := range t.Columns {
			if c.RefTable != "" && gone[strings.ToLower(c.RefTable)] {
				res.Notes = append(res.Notes, Note{Line: c.line, Table: t.Source, Column: c.Source,
					Text: fmt.Sprintf("the foreign key points to the table %s, which is not imported; it becomes an ordinary column", c.RefTable)})
				c.RefTable, c.RefCol, c.OnDelete = "", "", ""
			}
		}
	}
	indexes := res.Indexes[:0:0]
	for _, ix := range res.Indexes {
		if !gone[strings.ToLower(ix.Table)] {
			indexes = append(indexes, ix)
		}
	}
	res.Indexes = indexes
	// uwagi o tabelach, których nie ma, tylko by myliły
	notes := res.Notes[:0:0]
	for _, n := range res.Notes {
		if n.Table == "" || !gone[strings.ToLower(n.Table)] {
			notes = append(notes, n)
		}
	}
	res.Notes = notes
}

// Cascade makes the rows of child disappear with their parent record: the foreign key in the column gets
// on delete cascade, as a window with the rows under their record needs. It reports whether the script said
// something else, and then leaves a note.
func (res *Result) Cascade(child, column string) bool {
	for _, t := range res.Tables {
		if t.Name != child {
			continue
		}
		for _, c := range t.Columns {
			if c.Name != column || c.RefTable == "" || c.OnDelete == "cascade" {
				continue
			}
			was := c.OnDelete
			if was == "" {
				was = "nothing"
			}
			c.OnDelete = "cascade"
			res.Notes = append(res.Notes, Note{Line: c.line, Table: t.Source, Column: c.Source,
				Text: fmt.Sprintf("the foreign key gets on delete cascade (the script says %s), because the rows are edited under their parent record", was)})
			return true
		}
	}
	return false
}
