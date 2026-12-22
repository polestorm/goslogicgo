package program

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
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
func Seed(db *sql.DB, text string) error {
	s := seedReader{src: text, line: 1}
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
}

// space pomija odstępy i komentarze „--” do końca wiersza.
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

// word czyta słowo z liter, cyfr i podkreśleń; puste, gdy go tu nie ma.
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

// quoted czyta resztę napisu po otwierającym znaku; podwojony znak to on sam.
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

// name czyta nazwę tabeli albo kolumny i oddaje ją w cudzysłowie, gotową do zapytania.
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
	return `"` + strings.ReplaceAll(n, `"`, `""`) + `"`, nil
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
	case "true":
		return int64(1), nil
	case "false":
		return int64(0), nil
	}
	return nil, fmt.Errorf("expected a value: a text in single quotes, a number, null, true or false")
}

// statement czyta jeden insert i oddaje zapytanie z parametrami oraz wartości każdego wiersza.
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
	query += " values (" + strings.TrimSuffix(strings.Repeat("?, ", len(rows[0])), ", ") + ")"
	return query, rows, nil
}
