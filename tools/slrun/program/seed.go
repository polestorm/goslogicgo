package program

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/polestorm/goslogicgo/schema"
)

// Seed fills a new database from the text of seed.sql. The file holds rows and nothing else: statements of the
// form
//
//	insert into Name (Column, …) values (value, …), (value, …);
//
// where a value is a text in single quotes, a number, null, true or false, and -- starts a comment. Seed reads
// the statements itself and gives the database the values as parameters, so the file cannot attach another
// file, change settings of the engine or do anything else a row does not need. It matters where the author of
// a program is not the owner of the machine that runs it.
func Seed(db *sql.DB, text string) error { return SeedFor(db, text, "sqlite") }

// SeedFor is Seed for the engine "sqlite", "mysql" or "postgresql": names are quoted and parameters written the
// way of the engine, and true and false reach MySQL and PostgreSQL as logical values.
func SeedFor(db *sql.DB, text, engine string) error { return seed(db, text, engine, nil) }

// seed: with a schema, the number 1 or 0 in a logical column goes to MySQL and PostgreSQL as a logical value.
func seed(db *sql.DB, text, engine string, tables *schema.Schema) error {
	s := seedReader{src: text, line: 1, engine: strings.ToLower(engine), schema: tables}
	for {
		s.space()
		if s.pos >= len(s.src) {
			return nil
		}
		query, rows, err := s.statement()
		if err != nil {
			return fmt.Errorf("seed.sql:%d: %w", s.line, err)
		}
		for _, row := range rows {
			if _, err := db.Exec(query, row...); err != nil {
				return fmt.Errorf("seed.sql:%d: %w", s.line, err)
			}
		}
	}
}

type seedReader struct {
	src  string
	pos  int
	line int
	// engine: "sqlite" or empty, "mysql", "postgresql"
	engine string
	schema *schema.Schema
}

// space skips spaces and "--" comments up to the end of the line.
func (s *seedReader) space() {
	for s.pos < len(s.src) {
		switch c := s.src[s.pos]; {
		case c == '\n':
			s.line++
			s.pos++
		case c == ' ' || c == '\t' || c == '\r':
			s.pos++
		case strings.HasPrefix(s.src[s.pos:], "--"):
			for s.pos < len(s.src) && s.src[s.pos] != '\n' {
				s.pos++
			}
		default:
			return
		}
	}
}

// word reads a word of letters, digits and underscores; empty when there is none here.
func (s *seedReader) word() string {
	s.space()
	start := s.pos
	for s.pos < len(s.src) {
		r, size := utf8.DecodeRuneInString(s.src[s.pos:])
		if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			break
		}
		s.pos += size
	}
	return s.src[start:s.pos]
}

func (s *seedReader) keyword(want string) error {
	if got := s.word(); !strings.EqualFold(got, want) {
		return fmt.Errorf("expected %q; a seed file holds only insert into … values … statements", want)
	}
	return nil
}

func (s *seedReader) take(c byte) bool {
	s.space()
	if s.pos < len(s.src) && s.src[s.pos] == c {
		s.pos++
		return true
	}
	return false
}

// quoted reads the rest of a text after the opening character; the character doubled is the character itself.
func (s *seedReader) quoted(q byte) (string, error) {
	var b strings.Builder
	for s.pos < len(s.src) {
		c := s.src[s.pos]
		s.pos++
		if c == q {
			if s.pos < len(s.src) && s.src[s.pos] == q {
				s.pos++
				b.WriteByte(q)
				continue
			}
			return b.String(), nil
		}
		if c == '\n' {
			s.line++
		}
		b.WriteByte(c)
	}
	return "", fmt.Errorf("a quoted text does not end")
}

// name reads the name of a table or a column and returns it in quotes, ready for a query.
func (s *seedReader) name() (string, error) {
	var n string
	if s.take('"') {
		var err error
		if n, err = s.quoted('"'); err != nil {
			return "", err
		}
	} else {
		n = s.word()
	}
	if n == "" {
		return "", fmt.Errorf("expected a name")
	}
	if s.engine == "mysql" {
		return "`" + strings.ReplaceAll(n, "`", "``") + "`", nil
	}
	return `"` + strings.ReplaceAll(n, `"`, `""`) + `"`, nil
}

func (s *seedReader) table(quoted string) *schema.Table {
	if s.schema == nil {
		return nil
	}
	return s.schema.Table(plain(quoted))
}

// plain removes the quotes in which name returned the name.
func plain(quoted string) string {
	q := quoted[:1]
	return strings.ReplaceAll(quoted[1:len(quoted)-1], q+q, q)
}

func (s *seedReader) value() (any, error) {
	if s.take('\'') {
		return s.quoted('\'')
	}
	s.space()
	start := s.pos
	if s.pos < len(s.src) && (s.src[s.pos] == '-' || s.src[s.pos] == '+') {
		s.pos++
	}
	for s.pos < len(s.src) && (s.src[s.pos] == '.' || s.src[s.pos] >= '0' && s.src[s.pos] <= '9') {
		s.pos++
	}
	if num := s.src[start:s.pos]; num != "" {
		if i, err := strconv.ParseInt(num, 10, 64); err == nil {
			return i, nil
		}
		if f, err := strconv.ParseFloat(num, 64); err == nil {
			return f, nil
		}
		return nil, fmt.Errorf("%q is not a number", num)
	}
	switch w := strings.ToLower(s.word()); w {
	case "null":
		return nil, nil
	case "true", "false":
		if s.engine == "mysql" || s.engine == "postgresql" {
			return w == "true", nil
		}
		if w == "true" {
			return int64(1), nil
		}
		return int64(0), nil
	}
	return nil, fmt.Errorf("expected a value: a text in single quotes, a number, null, true or false")
}

// statement reads one insert and returns the query with parameters and the values of every row.
func (s *seedReader) statement() (string, [][]any, error) {
	if err := s.keyword("insert"); err != nil {
		return "", nil, err
	}
	if err := s.keyword("into"); err != nil {
		return "", nil, err
	}
	table, err := s.name()
	if err != nil {
		return "", nil, err
	}
	var columns []string
	if s.take('(') {
		for {
			column, err := s.name()
			if err != nil {
				return "", nil, err
			}
			columns = append(columns, column)
			if s.take(')') {
				break
			}
			if !s.take(',') {
				return "", nil, fmt.Errorf("expected , or ) in the list of columns")
			}
		}
	}
	if err := s.keyword("values"); err != nil {
		return "", nil, err
	}
	var rows [][]any
	for {
		if !s.take('(') {
			return "", nil, fmt.Errorf("expected ( before the values of a row")
		}
		var row []any
		for {
			v, err := s.value()
			if err != nil {
				return "", nil, err
			}
			row = append(row, v)
			if s.take(')') {
				break
			}
			if !s.take(',') {
				return "", nil, fmt.Errorf("expected , or ) in the values of a row")
			}
		}
		want := len(columns)
		if len(rows) > 0 {
			want = len(rows[0])
		}
		if want > 0 && len(row) != want {
			return "", nil, fmt.Errorf("a row has %d values where %d are expected", len(row), want)
		}
		rows = append(rows, row)
		if !s.take(',') {
			break
		}
	}
	if !s.take(';') {
		s.space()
		if s.pos < len(s.src) {
			return "", nil, fmt.Errorf("expected ; after the statement")
		}
	}
	query := "insert into " + table
	if len(columns) > 0 {
		query += " (" + strings.Join(columns, ", ") + ")"
	}
	if t := s.table(table); t != nil && s.engine != "" && s.engine != "sqlite" {
		for i := range rows[0] {
			c := (*schema.Column)(nil)
			switch {
			case len(columns) > 0:
				c = t.Column(plain(columns[i]))
			case i < len(t.Columns):
				c = t.Columns[i]
			}
			if c == nil || c.Type.Kind != schema.Bool {
				continue
			}
			for _, row := range rows {
				if n, ok := row[i].(int64); ok {
					row[i] = n != 0
				}
			}
		}
	}
	holes := make([]string, len(rows[0]))
	for i := range holes {
		holes[i] = "?"
		if s.engine == "postgresql" {
			holes[i] = "$" + strconv.Itoa(i+1)
		}
	}
	query += " values (" + strings.Join(holes, ", ") + ")"
	return query, rows, nil
}
