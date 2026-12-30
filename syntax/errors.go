package syntax

import (
	"fmt"
	"sort"
)

// Pos is a place in a source file. Line and Col start at 1; Col counts characters, not bytes. Offset is the
// byte offset from the start of the file.
type Pos struct {
	Line, Col, Offset int
}

// String returns the position as "line:col".
func (p Pos) String() string { return fmt.Sprintf("%d:%d", p.Line, p.Col) }

// Error codes. A code never changes its meaning; a program may translate the message by code.
const (
	ErrNotSlogic         = "syntax.not-slogic"          // the file does not start like a slogic file
	ErrTooManyErrors     = "syntax.too-many-errors"     // the error limit was reached
	ErrBadChar           = "syntax.bad-char"            // a character that cannot start any token
	ErrUnterminated      = "syntax.unterminated"        // a string, comment or sql( … ) without its end
	ErrUnexpected        = "syntax.unexpected"          // a token other than the one the grammar needs
	ErrDollar            = "syntax.dollar"              // a variable name without $
	ErrBareName          = "syntax.bare-name"           // a bare name used as a value
	ErrSingleQuote       = "syntax.single-quote"        // a 'text' outside sql( … )
	ErrSQLComment        = "syntax.sql-comment"         // -- inside sql( … ), where SQL comments do not exist
	ErrSQLVerb           = "syntax.sql-verb"            // sql( … ) does not start with select, insert, update or delete
	ErrUnknownType       = "syntax.unknown-type"        // a type name outside the fixed list
	ErrUnknownAction     = "syntax.unknown-action"      // before/after with a word that is not an action
	ErrMisplaced         = "syntax.misplaced"           // a declaration that does not belong in this kind of file
	ErrOutsideBlock      = "syntax.outside-block"       // a command at the top level of a file
	ErrRuleNotAssignment = "syntax.rule-not-assignment" // something other than an assignment in rules { … }
	ErrElseRequired      = "syntax.else-required"       // a conditional expression without else
	ErrAsNeedsBlock      = "syntax.as-needs-block"      // new [Window] as $name without a block
	ErrOutsideLoop       = "syntax.outside-loop"        // break or continue outside a loop
	ErrLetNeedsValue     = "syntax.let-needs-value"     // let without an initial value
	ErrNotStatement      = "syntax.not-statement"       // an expression whose value is not used
	ErrBadTarget         = "syntax.bad-target"          // an assignment to something that cannot hold a value
	ErrTooDeep           = "syntax.too-deep"            // nesting deeper than the limit

	ErrSQLUnexpected      = "sql.unexpected"       // a token other than the one the query grammar needs
	ErrSQLOutOfScope      = "sql.out-of-scope"     // a construct of SQL that slogic does not support
	ErrSQLUnknownFunction = "sql.unknown-function" // a function outside the fixed list
	ErrSQLWhereRequired   = "sql.where-required"   // update or delete without where
	ErrSQLColumnsRequired = "sql.columns-required" // insert without its list of columns
)

// Error is one problem found in a source file.
type Error struct {
	Code string // one of the Err… constants
	Msg  string // English message
	Pos  Pos
}

// Error returns "line:col: code: message".
func (e *Error) Error() string { return fmt.Sprintf("%s: %s: %s", e.Pos, e.Code, e.Msg) }

// DefaultMaxErrors is the number of errors reported for one file when [Options.MaxErrors] is zero.
const DefaultMaxErrors = 20

// errorList collects the errors of the lexer and the parser for one file and keeps the limit.
type errorList struct {
	errs     []*Error
	max      int
	overflow bool // there was an error above the limit
}

func (l *errorList) full() bool { return len(l.errs) >= l.max }

func (l *errorList) add(pos Pos, code, format string, args ...any) {
	if l.full() {
		l.overflow = true
		return
	}
	l.errs = append(l.errs, &Error{Code: code, Msg: fmt.Sprintf(format, args...), Pos: pos})
}

// finish orders the errors by place and adds the note about the limit.
func (l *errorList) finish() []*Error {
	sort.SliceStable(l.errs, func(i, j int) bool { return l.errs[i].Pos.Offset < l.errs[j].Pos.Offset })
	if l.overflow {
		last := l.errs[len(l.errs)-1].Pos
		l.errs = append(l.errs, &Error{
			Code: ErrTooManyErrors,
			Msg:  fmt.Sprintf("too many errors; the first %d are shown", l.max),
			Pos:  last,
		})
	}
	return l.errs
}
