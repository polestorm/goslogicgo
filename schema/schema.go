// Package schema reads the schema file of a slogic program: the engine-neutral description of the database
// that the compiler checks names and types against.
//
//	schema for sqlite;
//
//	create table Products (
//	    Id    int primary key auto,
//	    Name  text not null,
//	    Price decimal(12,2)
//	);
//
// The file is standard create table with the six slogic types; see docs/spec.md, chapter 13. Problems are
// reported as syntax.Error values with codes of the group "schema.".
package schema

import (
	"strings"

	"github.com/polestorm/goslogicgo/syntax"
)

// Dialects lists the database engines a schema file may name in its first statement.
var Dialects = []string{"sqlite", "mysql", "postgresql"}

// Kind is one of the six slogic types.
type Kind int

// The types of a column.
const (
	Text Kind = iota
	Int
	Decimal
	Bool
	Date
	DateTime
)

var kindNames = [...]string{"text", "int", "decimal", "bool", "date", "datetime"}

// String returns the slogic name of the type.
func (k Kind) String() string { return kindNames[k] }

// typeWords: the slogic names and the SQL standard names equivalent to them (ADR 0001 point 87).
var typeWords = map[string]Kind{
	"text": Text, "varchar": Text,
	"int": Int, "integer": Int,
	"decimal": Decimal, "numeric": Decimal,
	"bool": Bool, "boolean": Bool,
	"date":     Date,
	"datetime": DateTime, "timestamp": DateTime,
}

// Type is the type of a column.
type Type struct {
	Kind      Kind
	Precision int // decimal(Precision, Scale)
	Scale     int
	MaxLength int // varchar(MaxLength); 0 means no limit
}

// Reference is a foreign key: the table and the column a column points to.
type Reference struct {
	Table  syntax.Name
	Column syntax.Name // empty Text when the file names only the table: its primary key is meant
	// OnDelete says what the database does with this row when the row it points to is deleted: "cascade",
	// "set null" or "restrict"; empty when the file does not say, which means the database refuses.
	OnDelete string
}

// Default is the default value of a column as written: a number, a text, true, false, null, current_date or
// current_timestamp. Kind is "number", "text", "bool", "null" or "function".
type Default struct {
	Kind string
	Text string
}

// Column is a column of a table.
type Column struct {
	Name       syntax.Name
	Type       Type
	NotNull    bool // written not null, or part of the primary key
	PrimaryKey bool // part of the primary key
	Auto       bool // the key is given by the database
	Unique     bool
	Default    *Default
	References *Reference
	Native     string // the engine's own type after "native", or empty
}

// Table is a table with its columns in the order of the file.
type Table struct {
	Name       syntax.Name
	Columns    []*Column
	PrimaryKey []*Column   // in the order of the key
	Unique     [][]*Column // unique (a, b) written as a table constraint
	Checks     []*Check    // check ( … ) of the table and of its columns, in the order of the file
}

// Column returns the column with the given name, compared without regard to case, or nil.
func (t *Table) Column(name string) *Column {
	for _, c := range t.Columns {
		if strings.EqualFold(c.Name.Text, name) {
			return c
		}
	}
	return nil
}

// Schema is the contents of a schema file.
type Schema struct {
	Dialect string // one of Dialects; empty after an error in the first statement
	Tables  []*Table
	Indexes []*Index // create index, in the order of the file
}

// Table returns the table with the given name, compared without regard to case, or nil.
func (s *Schema) Table(name string) *Table {
	for _, t := range s.Tables {
		if strings.EqualFold(t.Name.Text, name) {
			return t
		}
	}
	return nil
}

// Error codes of the schema file.
const (
	ErrNoDialect        = "schema.no-dialect"        // the file does not start with schema for …;
	ErrUnknownDialect   = "schema.unknown-dialect"   // an engine outside Dialects
	ErrUnexpected       = "schema.unexpected"        // a token other than the one the grammar needs
	ErrUnsupported      = "schema.unsupported"       // a statement or constraint the schema file does not have
	ErrUnknownType      = "schema.unknown-type"      // a column type outside the list
	ErrDuplicate        = "schema.duplicate"         // a table or a column named twice
	ErrPrimaryKey       = "schema.primary-key"       // two primary keys, or a key column that does not exist
	ErrUnknownReference = "schema.unknown-reference" // references a table or column that does not exist
	ErrAuto             = "schema.auto"              // auto on a column that is not a single int primary key
	ErrDecimal          = "schema.decimal"           // decimal without precision and scale
	ErrOnDelete         = "schema.on-delete"         // on delete set null on a column that cannot be empty
	ErrCheck            = "schema.check"             // a check that names a column the table does not have
)
