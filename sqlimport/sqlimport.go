// Package sqlimport reads a database script written for SQLite, MySQL or PostgreSQL (create table, alter table)
// and writes the tables as a slogic schema file. Data (insert), indexes, views and everything else are skipped.
//
// Pakiet nie czyta całego SQL: bierze z poleceń tyle, ile mieści schemat slogic (sześć typów, klucz główny,
// klucz obcy z jednej kolumny, unique, default, auto), a o wszystkim, co pominął albo zmienił, mówi w Notes.
package sqlimport

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Dialects lists the flavours of SQL the reader knows.
var Dialects = []string{"sqlite", "mysql", "postgresql"}

// Note says what the reader skipped or changed.
type Note struct {
	Line   int    `json:"line"`
	Table  string `json:"table"`
	Column string `json:"column"`
	Text   string `json:"text"`
}

// Column is one column in slogic terms.
type Column struct {
	Name     string // nazwa w schemacie slogic
	Source   string // nazwa w skrypcie
	Type     string // text, varchar(n), int, decimal(p,s), bool, date, datetime
	NotNull  bool
	Unique   bool
	Auto     bool
	Default  string // gotowy zapis po słowie default; pusty, gdy brak
	RefTable string // nazwa tabeli w skrypcie
	RefCol   string
	OnDelete string
	line     int
	integer  bool // typ zapisany dokładnie jako INTEGER (SQLite: klucz taki nadaje baza)
	serial   bool
}

// Table is one table in slogic terms.
type Table struct {
	Name    string
	Source  string
	Columns []*Column
	Key     []string   // nazwy kolumn klucza głównego (ze skryptu)
	Unique  [][]string // unique z kilku kolumn
	Checks  []string   // gotowy zapis: [constraint Nazwa] check ( … )
	line    int
	checks  []rawCheck
}

// rawCheck to check ze skryptu: nazwa po constraint i tokeny warunku.
type rawCheck struct {
	name string
	cond []token
	line int
}

// Index is an index written with create index (or key inside a MySQL table).
type Index struct {
	Name    string
	Table   string   // nazwa tabeli w skrypcie
	Columns []string // nazwy kolumn w skrypcie
	Unique  bool
	line    int
}

// Result is what a script gave.
type Result struct {
	Dialect string // rozpoznany albo podany smak SQL
	Tables  []*Table
	Indexes []*Index
	Notes   []Note
	Inserts int // pominięte polecenia insert
}

type token struct {
	kind byte // 'w' słowo, 'q' nazwa w cudzysłowie, 's' napis, 'n' liczba, 'p' znak
	text string
	line int
}

func (t token) is(word string) bool { return t.kind == 'w' && strings.EqualFold(t.text, word) }

// Detect guesses the flavour of a script from what only one engine writes; "" when nothing tells.
func Detect(src []byte) string {
	text := string(src)
	score := map[string]int{}
	for dialect, patterns := range map[string][]string{
		"mysql":      {"`", `(?i)\bauto_increment\b`, `(?i)\bengine\s*=`, `(?i)\bunsigned\b`, `(?i)^\s*use\s+\S+;`, `(?i)/\*!\d+`},
		"sqlite":     {`(?i)\bautoincrement\b`, `(?i)^\s*pragma\b`, `(?i)\bwithout\s+rowid\b`, `(?i)create\s+table\s+(if\s+not\s+exists\s+)?\[`, `(?i)begin\s+transaction`},
		"postgresql": {`::\w`, `(?i)\b(big|small)?serial\b`, `(?i)^\s*\\c(onnect)?\b`, `(?i)alter\s+table\s+only\b`, `(?i)\bcharacter\s+varying\b`, `(?i)\bpg_catalog\b`, `(?i)set\s+search_path`, `(?i)\bnextval\s*\(`, `(?i)owner\s+to\b`, `(?i)\btimestamp\s+with(out)?\s+time\s+zone\b`},
	} {
		for _, p := range patterns {
			if p == "`" {
				if strings.Contains(text, p) {
					score[dialect] += 2
				}
				continue
			}
			if regexp.MustCompile("(?m)" + p).MatchString(text) {
				score[dialect]++
			}
		}
	}
	best, top := "", 0
	for _, d := range Dialects {
		if score[d] > top {
			best, top = d, score[d]
		}
	}
	return best
}

// scan dzieli skrypt na polecenia zakończone średnikiem. Komentarze i polecenia klienta (\c, DELIMITER) znikają.
func scan(src string, dialect string) [][]token {
	var out [][]token
	var cur []token
	line, i, depth := 1, 0, 0
	startOfLine := true
	emit := func(kind byte, text string, at int) { cur = append(cur, token{kind, text, at}) }
	for i < len(src) {
		c := src[i]
		switch {
		case c == '\n':
			line++
			i++
			startOfLine = true
			continue
		case c == ' ' || c == '\t' || c == '\r' || c == '\f':
			i++
			continue
		case c == '\\' && startOfLine, startOfLine && len(cur) == 0 && hasFoldPrefix(src[i:], "delimiter "):
			// polecenie klienta psql albo mysql: do końca wiersza
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		case c == '-' && i+1 < len(src) && src[i+1] == '-', c == '#' && dialect == "mysql":
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			end := strings.Index(src[i+2:], "*/")
			stop := len(src)
			if end >= 0 {
				stop = i + 2 + end + 2
			}
			line += strings.Count(src[i:stop], "\n")
			i = stop
			continue
		}
		startOfLine = false
		at := line
		switch {
		case c == '\'':
			var b strings.Builder
			i++
			for i < len(src) {
				if src[i] == '\\' && dialect == "mysql" && i+1 < len(src) {
					b.WriteByte(src[i+1])
					i += 2
					continue
				}
				if src[i] == '\'' {
					if i+1 < len(src) && src[i+1] == '\'' {
						b.WriteByte('\'')
						i += 2
						continue
					}
					i++
					break
				}
				if src[i] == '\n' {
					line++
				}
				b.WriteByte(src[i])
				i++
			}
			emit('s', b.String(), at)
		case c == '"' || c == '`' || c == '[':
			closing := c
			if c == '[' {
				closing = ']'
			}
			end := strings.IndexByte(src[i+1:], closing)
			if end < 0 || strings.Contains(src[i+1:i+1+end], "\n") {
				emit('p', string(c), at)
				i++
				break
			}
			emit('q', src[i+1:i+1+end], at)
			i += end + 2
		case c == '$' && dialect != "mysql" && dollarTag(src[i:]) != "":
			tag := dollarTag(src[i:])
			end := strings.Index(src[i+len(tag):], tag)
			stop := len(src)
			if end >= 0 {
				stop = i + len(tag) + end + len(tag)
			}
			emit('s', "", at)
			line += strings.Count(src[i:stop], "\n")
			i = stop
		case c >= '0' && c <= '9':
			j := i
			for j < len(src) && (src[j] >= '0' && src[j] <= '9' || src[j] == '.') {
				j++
			}
			emit('n', src[i:j], at)
			i = j
		case c == '_' || c >= 0x80 || unicode.IsLetter(rune(c)):
			j := i
			for j < len(src) && (src[j] == '_' || src[j] == '$' || src[j] >= 0x80 || src[j] >= '0' && src[j] <= '9' || unicode.IsLetter(rune(src[j]))) {
				j++
			}
			emit('w', src[i:j], at)
			i = j
		case c == ';' && depth == 0:
			if len(cur) > 0 {
				out = append(out, cur)
			}
			cur = nil
			i++
		default:
			if c == '(' {
				depth++
			} else if c == ')' && depth > 0 {
				depth--
			}
			if c == ':' && i+1 < len(src) && src[i+1] == ':' {
				emit('p', "::", at)
				i += 2
				break
			}
			emit('p', string(c), at)
			i++
		}
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

func hasFoldPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

var dollarRe = regexp.MustCompile(`^\$[A-Za-z_]*\$`)

func dollarTag(s string) string { return dollarRe.FindString(s) }

type reader struct {
	res    *Result
	byName map[string]*Table // klucz: nazwa ze skryptu małymi literami
	toks   []token
	i      int
}

func (r *reader) tok() token {
	if r.i < len(r.toks) {
		return r.toks[r.i]
	}
	return token{}
}
func (r *reader) w(word string) bool { return r.tok().is(word) }
func (r *reader) p(sign string) bool { t := r.tok(); return t.kind == 'p' && t.text == sign }
func (r *reader) eat(words ...string) bool {
	for k, word := range words {
		if r.i+k >= len(r.toks) || !r.toks[r.i+k].is(word) {
			return false
		}
	}
	r.i += len(words)
	return true
}
func (r *reader) note(line int, table, column, format string, args ...any) {
	r.res.Notes = append(r.res.Notes, Note{line, table, column, fmt.Sprintf(format, args...)})
}

// name czyta nazwę, także z przedrostkiem schematu albo bazy (public.album); zwraca ostatni człon.
func (r *reader) name() (string, bool) {
	t := r.tok()
	if t.kind != 'w' && t.kind != 'q' {
		return "", false
	}
	r.i++
	for r.p(".") && r.i+1 < len(r.toks) && (r.toks[r.i+1].kind == 'w' || r.toks[r.i+1].kind == 'q') {
		t = r.toks[r.i+1]
		r.i += 2
	}
	return t.text, true
}

// group pomija nawias z całą zawartością i zwraca tokeny ze środka.
func (r *reader) group() []token {
	if !r.p("(") {
		return nil
	}
	depth, start := 0, r.i+1
	for ; r.i < len(r.toks); r.i++ {
		if r.p("(") {
			depth++
		} else if r.p(")") {
			depth--
			if depth == 0 {
				r.i++
				return r.toks[start : r.i-1]
			}
		}
	}
	return r.toks[start:]
}

func names(toks []token) []string {
	var out []string
	for i := 0; i < len(toks); i++ {
		if toks[i].kind == 'w' || toks[i].kind == 'q' {
			out = append(out, toks[i].text)
			// długość indeksu (MySQL) i kierunek sortowania nie należą do nazwy
			for i+1 < len(toks) && !(toks[i+1].kind == 'p' && toks[i+1].text == ",") {
				i++
			}
		}
	}
	return out
}

// Convert reads a script. The dialect is one of Dialects or "" to detect it.
func Convert(src []byte, dialect string) *Result {
	dialect = strings.ToLower(dialect)
	if dialect == "" {
		dialect = Detect(src)
	}
	res := &Result{Dialect: dialect}
	r := &reader{res: res, byName: map[string]*Table{}}
	skipped := map[string]int{}
	for _, st := range scan(string(src), dialect) {
		r.toks, r.i = st, 0
		switch {
		case r.w("insert"), r.w("replace"), r.w("copy"):
			res.Inserts++
		case r.w("create"):
			r.i++
			temporary := false
			for r.w("temp") || r.w("temporary") || r.w("unlogged") || r.w("global") || r.w("local") || r.w("or") || r.w("replace") {
				temporary = temporary || r.w("temp") || r.w("temporary")
				r.i++
			}
			if r.w("table") && temporary {
				// tabela tymczasowa (zwykle w treści procedury) nie należy do schematu
			} else if r.w("table") {
				r.i++
				r.eat("if", "not", "exists")
				r.table(st[0].line)
			} else if r.w("index") || r.w("unique") && r.i+1 < len(r.toks) && r.toks[r.i+1].is("index") {
				r.index(st[0].line)
			} else if !r.w("database") && !r.w("schema") && !r.w("sequence") {
				skipped["create "+strings.ToLower(r.tok().text)]++
			}
		case r.w("alter"):
			r.i++
			if r.w("table") {
				r.i++
				r.eat("if", "exists")
				r.eat("only")
				r.alter(st[0].line)
			}
		}
	}
	var kinds []string
	for k := range skipped {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, k := range kinds {
		r.note(0, "", "", "skipped %d × %s", skipped[k], k)
	}
	if res.Inserts > 0 {
		r.note(0, "", "", "data is not imported: %d insert statements skipped", res.Inserts)
	}
	r.finish()
	return res
}

func (r *reader) table(line int) {
	source, ok := r.name()
	if !ok || !r.p("(") {
		return // create table … as select i podobne
	}
	if r.byName[strings.ToLower(source)] != nil {
		r.note(line, source, "", "the table is created twice; the first one stays")
		return
	}
	t := &Table{Source: source, line: line}
	r.res.Tables = append(r.res.Tables, t)
	r.byName[strings.ToLower(source)] = t
	body := r.group()
	// części listy: kolumny i ograniczenia, rozdzielone przecinkami poza nawiasami
	var parts [][]token
	depth, start := 0, 0
	for i, tk := range body {
		if tk.kind == 'p' {
			switch tk.text {
			case "(":
				depth++
			case ")":
				depth--
			case ",":
				if depth == 0 {
					parts = append(parts, body[start:i])
					start = i + 1
				}
			}
		}
	}
	parts = append(parts, body[start:])
	for _, part := range parts {
		if len(part) == 0 {
			continue
		}
		sub := &reader{res: r.res, byName: r.byName, toks: part}
		if !sub.constraint(t) {
			sub.column(t)
		}
	}
}

// constraint czyta ograniczenie tabeli; false znaczy, że to kolumna.
func (r *reader) constraint(t *Table) bool {
	line := r.tok().line
	named := ""
	if r.w("constraint") {
		r.i++
		if !r.w("primary") && !r.w("unique") && !r.w("foreign") && !r.w("check") {
			named, _ = r.name()
		}
	}
	if r.w("unique") {
		cols, ok := r.uniqueList()
		if ok && len(cols) > 0 {
			t.Unique = append(t.Unique, cols)
		}
		return ok
	}
	switch {
	case r.eat("primary", "key"):
		cols := names(r.group())
		if len(t.Key) > 0 {
			r.note(line, t.Source, "", "a second primary key is skipped")
		} else {
			t.Key = cols
		}
	case r.eat("foreign", "key"):
		if !r.p("(") {
			r.name()
		}
		r.foreign(t, names(r.group()), line)
	case r.w("check"):
		r.i++
		t.checks = append(t.checks, rawCheck{named, r.group(), line})
	case (r.w("key") || r.w("index") || r.w("fulltext") || r.w("spatial")) && r.i+1 < len(r.toks) &&
		(r.toks[r.i+1].kind == 'q' || r.toks[r.i+1].kind == 'w' || r.toks[r.i+1].text == "("):
		// indeks MySQL w środku create table: key nazwa (kolumny)
		plain := r.w("key") || r.w("index")
		r.i++
		name := ""
		if !r.p("(") {
			name, _ = r.name()
		}
		for r.i < len(r.toks) && !r.p("(") {
			r.i++ // using btree
		}
		if cols := names(r.group()); plain && name != "" && len(cols) > 0 {
			r.res.Indexes = append(r.res.Indexes, &Index{Name: name, Table: t.Source, Columns: cols, line: line})
		}
	case r.w("exclude"), r.w("like"):
		r.note(line, t.Source, "", "%s is skipped", strings.ToLower(r.tok().text))
	default:
		return false
	}
	return true
}

// uniqueList czyta unique [key|index] [nazwa] (kolumny) jako ograniczenie tabeli; false, gdy to nie ono.
func (r *reader) uniqueList() ([]string, bool) {
	save := r.i
	r.i++
	if r.w("key") || r.w("index") {
		r.i++
	}
	if !r.p("(") {
		if _, ok := r.name(); !ok || !r.p("(") {
			r.i = save
			return nil, false
		}
	}
	return names(r.group()), true
}

func (r *reader) foreign(t *Table, cols []string, line int) {
	if !r.eat("references") {
		return
	}
	target, _ := r.name()
	refCols := names(r.group())
	onDelete := r.actions()
	if len(cols) != 1 {
		r.note(line, t.Source, "", "a foreign key of several columns (%s) is skipped", strings.Join(cols, ", "))
		return
	}
	c := t.column(cols[0])
	if c == nil {
		return
	}
	c.RefTable, c.OnDelete = target, onDelete
	if len(refCols) == 1 {
		c.RefCol = refCols[0]
	}
}

// actions czyta on delete … i on update …, match, deferrable; zwraca akcję on delete w zapisie slogic.
func (r *reader) actions() string {
	onDelete := ""
	for {
		switch {
		case r.eat("on", "delete"), r.eat("on", "update"):
			deleting := r.toks[r.i-1].is("delete")
			action := ""
			switch {
			case r.eat("cascade"):
				action = "cascade"
			case r.eat("restrict"):
				action = "restrict"
			case r.eat("set", "null"):
				action = "set null"
			case r.eat("set", "default"), r.eat("no", "action"):
			default:
				return onDelete
			}
			if deleting {
				onDelete = action
			}
		case r.eat("match"):
			r.i++
		case r.eat("not", "deferrable"), r.eat("deferrable"), r.eat("initially", "deferred"), r.eat("initially", "immediate"), r.eat("not", "valid"):
		default:
			return onDelete
		}
	}
}

func (t *Table) column(source string) *Column {
	for _, c := range t.Columns {
		if strings.EqualFold(c.Source, source) {
			return c
		}
	}
	return nil
}

// typeWords: słowa, z których może składać się nazwa typu po pierwszym.
var typeTail = map[string]bool{"varying": true, "precision": true, "unsigned": true, "signed": true, "zerofill": true,
	"with": true, "without": true, "time": true, "zone": true, "local": true, "large": true, "object": true, "national": true}

func (r *reader) column(t *Table) {
	line := r.tok().line
	source, ok := r.name()
	if !ok {
		return
	}
	if t.column(source) != nil {
		r.note(line, t.Source, source, "the column is declared twice; the first one stays")
		return
	}
	c := &Column{Source: source, line: line}
	// typ: słowa do nawiasu albo do pierwszego słowa ograniczenia
	var words []string
	for r.tok().kind == 'w' && (len(words) == 0 && !columnWord(r.tok().text) || len(words) > 0 && typeTail[strings.ToLower(r.tok().text)]) {
		words = append(words, strings.ToLower(r.tok().text))
		r.i++
	}
	var size []int
	var sizeToks []token
	if r.p("(") {
		sizeToks = r.group()
		for _, tk := range sizeToks {
			if tk.kind == 'n' {
				n, _ := strconv.Atoi(tk.text)
				size = append(size, n)
			}
		}
	}
	for r.tok().kind == 'w' && typeTail[strings.ToLower(r.tok().text)] {
		words = append(words, strings.ToLower(r.tok().text))
		r.i++
	}
	for r.p("[") { // tablica PostgreSQL
		r.i++
		words = append(words, "[]")
	}
	if len(words) == 1 && words[0] == "blob" && r.eat("sub_type", "text") {
		words[0] = "text" // zapis tekstu w niektórych skryptach: BLOB SUB_TYPE TEXT
	}
	typ := strings.Join(words, " ")
	keep := r.mapType(t, c, typ, size)
	inlineKey := false
	for r.i < len(r.toks) {
		at := r.tok().line
		switch {
		case r.eat("constraint"):
			r.name()
		case r.eat("not", "null"):
			c.NotNull = true
		case r.eat("null"):
		case r.eat("primary", "key"):
			inlineKey = true
			r.eat("asc")
			r.eat("desc")
			if r.eat("on", "conflict") {
				r.i++
			}
		case r.eat("autoincrement"), r.eat("auto_increment"):
			c.serial = true
		case r.eat("unique"):
			r.eat("key")
			c.Unique = true
		case r.eat("key"):
			inlineKey = true
		case r.eat("default"):
			r.defaultValue(t, c)
		case r.eat("references"):
			target, _ := r.name()
			refCols := names(r.group())
			c.RefTable, c.OnDelete = target, r.actions()
			if len(refCols) == 1 {
				c.RefCol = refCols[0]
			}
		case r.eat("generated"):
			// generated always|by default as identity [(…)] albo generated always as (wyrażenie) stored
			r.eat("always")
			r.eat("by", "default")
			r.eat("as")
			if r.eat("identity") {
				c.serial = true
				r.group()
			} else {
				r.group()
				r.eat("stored")
				r.eat("virtual")
				r.note(at, t.Source, source, "a computed column becomes an ordinary one")
			}
		case r.eat("check"):
			t.checks = append(t.checks, rawCheck{"", r.group(), at})
		case r.eat("collate"), r.eat("comment"), r.eat("character", "set"), r.eat("charset"), r.eat("on", "conflict"):
			r.i++
		case r.eat("on", "update"):
			r.i++
			r.group()
		case r.eat("unsigned"), r.eat("zerofill"), r.eat("signed"), r.eat("binary"), r.eat("stored"), r.eat("virtual"),
			r.eat("visible"), r.eat("invisible"):
		default:
			r.i++
		}
	}
	if !keep {
		return
	}
	t.Columns = append(t.Columns, c)
	if inlineKey {
		if len(t.Key) > 0 {
			r.note(line, t.Source, source, "a second primary key is skipped")
		} else {
			t.Key = []string{source}
		}
	}
}

// columnWord mówi, czy słowo zaczyna ograniczenie kolumny, a nie typ (SQLite pozwala pominąć typ).
func columnWord(word string) bool {
	switch strings.ToLower(word) {
	case "not", "null", "primary", "unique", "default", "references", "check", "constraint", "collate", "generated",
		"autoincrement", "auto_increment", "comment", "key":
		return true
	}
	return false
}

// mapType ustawia typ slogic; false znaczy, że kolumny nie da się przenieść.
func (r *reader) mapType(t *Table, c *Column, typ string, size []int) bool {
	base := strings.TrimSpace(strings.NewReplacer(" unsigned", "", " signed", "", " zerofill", "").Replace(typ))
	note := func(format string, args ...any) { r.note(c.line, t.Source, c.Source, format, args...) }
	if strings.HasSuffix(base, "[]") {
		c.Type = "text"
		note("an array (%s) becomes text", typ)
		return true
	}
	switch base {
	case "int", "integer", "smallint", "bigint", "mediumint", "int2", "int4", "int8", "year", "tinyint":
		c.Type = "int"
		c.integer = base == "integer"
		if base == "tinyint" && len(size) == 1 && size[0] == 1 {
			c.Type = "bool"
		}
	case "serial", "bigserial", "smallserial", "serial4", "serial8", "serial2":
		c.Type, c.serial = "int", true
	case "bool", "boolean", "bit":
		c.Type = "bool"
		if base == "bit" && len(size) == 1 && size[0] > 1 {
			c.Type = "int"
			note("bit(%d) becomes int", size[0])
		}
	case "decimal", "numeric", "dec", "number":
		switch {
		case len(size) == 2:
			c.Type = fmt.Sprintf("decimal(%d,%d)", size[0], size[1])
		case len(size) == 1:
			c.Type = fmt.Sprintf("decimal(%d,0)", size[0])
		default:
			c.Type = "decimal(18,4)"
			note("%s without a precision becomes decimal(18,4)", base)
		}
	case "money", "smallmoney":
		c.Type = "decimal(19,4)"
	case "real", "float", "double", "double precision", "float4", "float8":
		c.Type = "decimal(18,6)"
		note("the floating point type %s becomes decimal(18,6)", base)
	case "char", "character", "nchar", "varchar", "nvarchar", "character varying", "varchar2", "nvarchar2", "bpchar",
		"national character", "national character varying", "national char", "national varchar":
		c.Type = "text"
		if len(size) == 1 && size[0] > 0 {
			c.Type = fmt.Sprintf("varchar(%d)", size[0])
		}
	case "text", "tinytext", "mediumtext", "longtext", "clob", "ntext", "citext", "string", "":
		c.Type = "text"
	case "uuid", "json", "jsonb", "xml", "inet", "cidr", "macaddr", "interval", "time", "time without time zone",
		"time with time zone", "timetz", "enum", "set", "tsvector", "point", "geometry":
		c.Type = "text"
		note("the type %s becomes text", base)
	case "date":
		c.Type = "date"
	case "datetime", "timestamp", "timestamptz", "smalldatetime", "datetime2", "timestamp without time zone",
		"timestamp with time zone", "timestamp with local time zone":
		c.Type = "datetime"
	case "blob", "tinyblob", "mediumblob", "longblob", "bytea", "binary", "varbinary", "image", "binary large object":
		note("the binary column (%s) is skipped; slogic has no type for it", base)
		return false
	default:
		c.Type = "text"
		note("the unknown type %s becomes text", typ)
	}
	return true
}

// defaultValue czyta wartość domyślną do następnego słowa ograniczenia.
func (r *reader) defaultValue(t *Table, c *Column) {
	line := r.tok().line
	start := r.i
	depth := 0
	for r.i < len(r.toks) {
		tk := r.tok()
		if tk.kind == 'p' && tk.text == "(" {
			depth++
		} else if tk.kind == 'p' && tk.text == ")" {
			depth--
		} else if depth == 0 && r.i > start && tk.kind == 'w' && columnWord(tk.text) && !tk.is("null") {
			break
		} else if depth == 0 && r.i > start && (tk.is("on") || tk.is("unsigned")) {
			break
		}
		r.i++
	}
	expr := r.toks[start:r.i]
	var written []string
	for _, tk := range expr {
		written = append(written, tk.text)
	}
	// rzutowanie PostgreSQL ('x'::character varying) i nawiasy wokół całości nie należą do wartości
	for k, tk := range expr {
		if tk.kind == 'p' && tk.text == "::" {
			expr = expr[:k]
			break
		}
	}
	for len(expr) >= 2 && expr[0].text == "(" && expr[0].kind == 'p' && expr[len(expr)-1].text == ")" && expr[len(expr)-1].kind == 'p' {
		expr = expr[1 : len(expr)-1]
	}
	if len(expr) == 0 {
		return
	}
	first := expr[0]
	sign := ""
	if first.kind == 'p' && (first.text == "-" || first.text == "+") && len(expr) == 2 && expr[1].kind == 'n' {
		if first.text == "-" {
			sign = "-"
		}
		expr, first = expr[1:], expr[1]
	}
	lower := strings.ToLower(first.text)
	switch {
	case len(expr) == 1 && first.kind == 'n':
		if c.Type == "bool" {
			c.Default = map[bool]string{true: "true", false: "false"}[first.text != "0"]
			return
		}
		c.Default = sign + first.text
	case len(expr) == 1 && first.kind == 's':
		if c.Type == "bool" {
			switch strings.ToLower(first.text) {
			case "1", "t", "true", "y", "yes":
				c.Default = "true"
				return
			case "0", "f", "false", "n", "no":
				c.Default = "false"
				return
			}
		}
		c.Default = "'" + strings.ReplaceAll(first.text, "'", "''") + "'"
	case len(expr) == 1 && first.kind == 'w' && (lower == "true" || lower == "false") && c.Type == "bool":
		c.Default = lower
	case len(expr) == 1 && first.kind == 'w' && lower == "null":
	case first.kind == 'w' && (lower == "current_timestamp" || lower == "now" || lower == "localtimestamp" || lower == "getdate") && (c.Type == "datetime" || c.Type == "date"):
		c.Default = "current_timestamp"
		if c.Type == "date" {
			c.Default = "current_date"
		}
	case first.kind == 'w' && lower == "current_date" && c.Type == "date":
		c.Default = "current_date"
	case first.kind == 'w' && lower == "nextval":
		c.serial = true
	default:
		r.note(line, t.Source, c.Source, "the default value %s is skipped", strings.Join(written, " "))
	}
}

// alter czyta alter table: dodanie klucza głównego, obcego i unique oraz zmianę kolumny na numerowaną przez bazę.
func (r *reader) alter(line int) {
	source, ok := r.name()
	if !ok {
		return
	}
	t := r.byName[strings.ToLower(source)]
	if t == nil {
		return
	}
	for r.i < len(r.toks) {
		switch {
		case r.eat("add"):
			if r.eat("constraint") {
				r.name()
			}
			switch {
			case r.eat("primary", "key"):
				cols := names(r.group())
				if len(t.Key) == 0 {
					t.Key = cols
				}
			case r.eat("foreign", "key"):
				if !r.p("(") {
					r.name()
				}
				r.foreign(t, names(r.group()), line)
			case r.w("unique"):
				r.i++
				if r.w("key") || r.w("index") {
					r.i++
				}
				if !r.p("(") {
					r.name()
				}
				if cols := names(r.group()); len(cols) > 0 {
					t.Unique = append(t.Unique, cols)
				}
			case r.eat("generated"):
				// alter column … add generated … as identity (obsługiwane niżej)
			}
		case r.eat("alter"), r.eat("modify"), r.eat("change"):
			r.eat("column")
			name, _ := r.name()
			c := t.column(name)
			for r.i < len(r.toks) && !r.p(",") {
				if c != nil && (r.w("nextval") || r.w("identity") || r.w("auto_increment")) {
					c.serial = true
				}
				if r.p("(") {
					for _, tk := range r.group() {
						if c != nil && tk.is("nextval") {
							c.serial = true
						}
					}
					continue
				}
				r.i++
			}
		default:
			r.i++
		}
		// następna akcja po przecinku
		for r.i < len(r.toks) && !r.p(",") && !r.w("add") && !r.w("alter") && !r.w("modify") && !r.w("change") {
			if r.p("(") {
				r.group()
				continue
			}
			r.i++
		}
		if r.p(",") {
			r.i++
		}
	}
}

// index czyta create [unique] index nazwa on tabela (kolumny); indeks z wyrażeniem albo z warunkiem where
// nie mieści się w pliku schematu.
func (r *reader) index(line int) {
	unique := r.eat("unique")
	r.eat("index")
	r.eat("concurrently")
	r.eat("if", "not", "exists")
	name, _ := r.name()
	if !r.eat("on") {
		return
	}
	r.eat("only")
	table, _ := r.name()
	if r.eat("using") {
		r.i++
	}
	body := r.group()
	for _, tk := range body {
		if tk.kind == 'p' && tk.text == "(" {
			r.note(line, table, "", "the index %s is on an expression; it is skipped", name)
			return
		}
	}
	if r.w("where") {
		r.note(line, table, "", "the index %s has a condition (where); it is skipped", name)
		return
	}
	if cols := names(body); name != "" && len(cols) > 0 {
		r.res.Indexes = append(r.res.Indexes, &Index{Name: name, Table: table, Columns: cols, Unique: unique, line: line})
	}
}
