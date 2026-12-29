// Package sqlimport takes a database script written for SQLite, MySQL or PostgreSQL and writes its tables as
// a slogic schema file. The script is read by gosqldiffgo (package sqlread); this package turns the result into
// slogic terms. Data (insert), views and everything else outside the tables are skipped.
//
// Pakiet bierze z odczytanego schematu tyle, ile mieści schemat slogic (sześć typów, klucz główny, klucz obcy
// z jednej kolumny, unique, default, auto, proste warunki check, indeksy na kolumnach), a o wszystkim, co
// pominął albo zmienił, mówi w Notes. Uwagi tego pakietu nie mają numeru wiersza: model gosqldiffgo ich nie
// niesie; wiersz mają tylko uwagi samego czytnika.
package sqlimport

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	ds "github.com/polestorm/gosqldiffgo/schema"
	"github.com/polestorm/gosqldiffgo/sqlread"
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
func Detect(src []byte) string { return string(sqlread.Detect(src)) }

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
			// podwojony znak zamykający jest częścią nazwy: "a""b" to nazwa a"b
			var name strings.Builder
			end := -1
			for j := i + 1; j < len(src) && src[j] != '\n'; j++ {
				if src[j] != closing {
					name.WriteByte(src[j])
					continue
				}
				if closing != ']' && j+1 < len(src) && src[j+1] == closing {
					name.WriteByte(closing)
					j++
					continue
				}
				end = j
				break
			}
			if end < 0 {
				emit('p', string(c), at)
				i++
				break
			}
			emit('q', name.String(), at)
			i = end + 1
		case c == '$' && dialect != "mysql" && dollarTag(src[i:]) != "":
			tag := dollarTag(src[i:])
			end := strings.Index(src[i+len(tag):], tag)
			stop := len(src)
			if end >= 0 {
				stop = i + len(tag) + end + len(tag)
				emit('s', src[i+len(tag):i+len(tag)+end], at)
			} else {
				emit('p', "$", at) // niedomknięty napis: znak, którego warunek nie przyjmie, zamiast pustego tekstu
			}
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
	res *Result
}

func (r *reader) note(line int, table, column, format string, args ...any) {
	r.res.Notes = append(r.res.Notes, Note{line, table, column, fmt.Sprintf(format, args...)})
}

// column szuka kolumny po nazwie ze skryptu. Nazwy porównuje ta sama reguła co w czytniku skryptu (wielkość liter
// nie liczy się tylko w ASCII), więc dwie kolumny, które czytnik uznał za różne, nie mylą się ze sobą.
func (t *Table) column(source string) *Column {
	for _, c := range t.Columns {
		if ds.SameName(c.Source, source) {
			return c
		}
	}
	return nil
}

// find szuka tabeli po nazwie ze skryptu, tak samo jak column
func find(tables []*Table, source string) *Table {
	for _, t := range tables {
		if ds.SameName(t.Source, source) {
			return t
		}
	}
	return nil
}

// maxSize to największa liczba w nawiasie typu, jaką czyta plik schematu
const maxSize = 1000000

// decimalType oddaje typ schematu, który mieści liczby kolumny o tej precyzji i skali. Bazy pozwalają na skalę
// ujemną (numeric(5,-2)) i większą od precyzji (numeric(2,4)), plik schematu nie.
func decimalType(precision, scale int) string {
	if precision < 1 || precision > maxSize || scale > maxSize || scale < -maxSize {
		return "decimal(18,4)"
	}
	if scale < 0 {
		precision, scale = precision-scale, 0
	}
	precision = max(precision, scale)
	if precision > maxSize {
		return "decimal(18,4)"
	}
	return fmt.Sprintf("decimal(%d,%d)", precision, scale)
}

// typeWords: słowa, z których może składać się nazwa typu po pierwszym.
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
		if len(size) == 0 || len(size) > 2 {
			c.Type = "decimal(18,4)"
			note("%s without a precision becomes decimal(18,4)", base)
			break
		}
		precision, scale := size[0], 0
		if len(size) == 2 {
			scale = size[1]
		}
		c.Type = decimalType(precision, scale)
		if c.Type != fmt.Sprintf("decimal(%d,%d)", precision, scale) {
			note("%s(%d,%d) becomes %s", base, precision, scale, c.Type)
		}
	case "money", "smallmoney":
		c.Type = "decimal(19,4)"
	case "real", "float", "double", "double precision", "float4", "float8":
		c.Type = "decimal(18,6)"
		note("the floating point type %s becomes decimal(18,6)", base)
	case "char", "character", "nchar", "varchar", "nvarchar", "character varying", "varchar2", "nvarchar2", "bpchar",
		"national character", "national character varying", "national char", "national varchar":
		c.Type = "text"
		if len(size) == 1 && size[0] > maxSize {
			note("%s(%d) becomes text", base, size[0])
		} else if len(size) == 1 && size[0] > 0 {
			c.Type = fmt.Sprintf("varchar(%d)", size[0])
		}
	case "text", "tinytext", "mediumtext", "longtext", "clob", "ntext", "citext", "string", "":
		c.Type = "text"
	case "tsvector", "tsquery":
		note("the search column (%s) is skipped; the database fills it, and slogic has no type for it", base)
		return false
	case "uuid", "json", "jsonb", "xml", "inet", "cidr", "macaddr", "interval", "time", "time without time zone",
		"time with time zone", "timetz", "enum", "set", "point", "geometry":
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
