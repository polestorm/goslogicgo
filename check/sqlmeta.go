package check

import (
	"strings"

	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// The structure of the database: library sqlmeta; (ADR 0001 points 192 to 198).

// metaColumns: the columns of the rows of sqlmeta, by function in lower case.
var metaColumns = map[string][]Column{
	"tables": metaColumn("Name", schema.Text),
	"fields": metaColumn("Name", schema.Text, "Type", schema.Text, "Length", schema.Int, "Scale", schema.Int, "NativeType", schema.Text,
		"Required", schema.Bool, "Key", schema.Bool, "Auto", schema.Bool, "RefTable", schema.Text),
	"indexes": metaColumn("Name", schema.Text, "Fields", schema.Text, "Unique", schema.Bool),
}

func metaColumn(pairs ...any) []Column {
	var out []Column
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, Column{Name: pairs[i].(string), Kind: pairs[i+1].(schema.Kind), Known: true})
	}
	return out
}

// SQLMetaColumns gives the columns of the rows a function of sqlmeta gives, or nil when it gives none.
func SQLMetaColumns(function string) []Column {
	return append([]Column(nil), metaColumns[strings.ToLower(function)]...)
}

// isMeta: the call is one of sqlmeta, which the program named in app.slogic.
func (p *program) isMeta(x *syntax.CallExpr) bool {
	return p.meta && x != nil && x.File != nil && strings.EqualFold(x.File.Text, syntax.SQLMeta)
}

// metaRows: the call gives rows of sqlmeta.
func (p *program) metaRows(x *syntax.CallExpr) (typ, bool) {
	if !p.isMeta(x) {
		return typ{}, false
	}
	list, ok := metaColumns[strings.ToLower(x.Name.Text)]
	if !ok {
		return typ{}, false
	}
	rows := typ{k: kRows}
	for _, c := range list {
		rows.cols = append(rows.cols, column{c.Name, schemaType(schema.Type{Kind: c.Kind})})
	}
	return rows, true
}

// metaCall checks the name and the number of values of a call of sqlmeta.
func (c *fileCheck) metaCall(x *syntax.CallExpr) {
	c.p.spelling(c.f.name, *x.File, syntax.SQLMeta, "")
	fn, ok := syntax.SQLMetaFunction(x.Name.Text)
	if !ok {
		if strings.EqualFold(x.Name.Text, "rows") {
			c.report(x.Name.Pos, ErrGridNotSupported, "sqlmeta.rows does not run yet: the form library has no grid whose columns are known only when the program runs")
			return
		}
		c.report(x.Name.Pos, ErrUnknownFunction, "sqlmeta has no function %s", x.Name.Text)
		return
	}
	c.p.spelling(c.f.name, x.Name, fn.Name, "")
	if n := len(x.Args); n != fn.MinArgs {
		c.report(x.Name.Pos, ErrArgCount, "sqlmeta.%s takes %d %s, found %d", fn.Name, fn.MinArgs, plural(fn.MinArgs, "value"), n)
	}
	c.database(x.File.Pos)
}

// metaType: the type of a call of sqlmeta used as a value. Its rows go only to a grid and a for loop.
func (t *typeCheck) metaType(x *syntax.CallExpr, args []typ) typ {
	fn, ok := syntax.SQLMetaFunction(x.Name.Text)
	if !ok {
		return typ{} // the check of names reports it
	}
	t.metaArgs(x, args)
	if fn.Result == syntax.SQLMetaRows {
		t.report(x.Name.Pos, ErrTypeMismatch, "sqlmeta.%s gives rows, which stand in a grid (grid [Name] for sqlmeta.%s) or in a loop (for $row in sqlmeta.%s)",
			fn.Name, fn.Signature, fn.Signature)
		return typ{}
	}
	return typ{k: kBool}
}

// metaArgs: the names of a table and of a field are texts.
func (t *typeCheck) metaArgs(x *syntax.CallExpr, args []typ) {
	for i, a := range args {
		what := "the name of the table"
		if i == 1 {
			what = "the name of the field"
		}
		t.assign(exprPos(x.Args[i]), typ{k: kText}, a, what)
	}
}

// metaSource checks the values of a function that a grid is bound to.
func (t *typeCheck) metaSource(x *syntax.CallExpr) {
	if x == nil {
		return
	}
	var args []typ
	for _, a := range x.Args {
		args = append(args, t.any(a))
	}
	if _, rows := t.c.p.metaRows(x); rows {
		t.metaArgs(x, args)
	}
}
