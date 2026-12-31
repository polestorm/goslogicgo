package check

import (
	"strings"

	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// fileCheck walks the tree of one file.
type fileCheck struct {
	p          *program
	f          *sourceFile
	noDatabase bool       // the missing database is already reported in this file
	form       *form.Form // the form of the window; nil in a file without a window and when we do not read forms
	noForm     bool       // a control in a file without a window is already reported
}

func (c *fileCheck) report(pos syntax.Pos, code, format string, args ...any) {
	c.p.report(c.f.name, pos, code, format, args...)
}

func (c *fileCheck) run() {
	if d := c.f.form(); d != nil && c.p.forms != nil {
		c.form = c.p.forms[strings.ToLower(d.Name.Text)]
	}
	for _, d := range c.f.tree.Decls {
		switch d := d.(type) {
		case *syntax.FormDecl:
			base := c.f.name[:len(c.f.name)-len(".slogic")]
			if !strings.EqualFold(d.Name.Text, base) {
				c.report(d.Name.Pos, ErrFileName, "the file %s must start with form [%s]", c.f.name, base)
			} else {
				c.window(d.Name)
			}
			if d.Source != nil {
				c.source(*d.Source)
				// the record of a window is read, saved and deleted by its key: a table without a key cannot be the
				// table of a window
				if d.Source.Table != nil && c.p.schema != nil && !c.p.schemaBad {
					if t := c.p.schema.Table(d.Source.Table.Text); t != nil && len(t.PrimaryKey) == 0 {
						c.report(d.Source.Table.Pos, ErrKeyCount, "table %s has no primary key, so a window cannot hold its record", t.Name.Text)
					}
				}
			}
			if d.Autosave && (d.Source == nil || d.Source.Table == nil) {
				c.report(d.Name.Pos, ErrAutosave, "autosave needs a window of one record: form [%s] for @Table autosave;", d.Name.Text)
			} else if d.Source != nil && d.Source.Table == nil && (d.Source.SQL != nil || d.Source.Var != nil || d.Source.Call != nil) {
				c.report(d.Name.Pos, ErrNoRecord, "a window holds one record of a table: form [%s] for @Table;", d.Name.Text)
			}
		case *syntax.BindDecl:
			c.grid(d.Name)
			// The language knows both, the machine runs neither yet (ADR 0001 point 180).
			if d.Of != nil {
				c.grid(*d.Of)
				c.report(d.Of.Pos, ErrGridNotSupported, "rows that belong to a row of another grid do not run yet; show them in a window opened from the row of [%s]", d.Of.Text)
			}
			if d.Source.Var != nil {
				c.report(d.Source.Var.Pos, ErrGridNotSupported, "a grid filled from a variable does not run yet; give it a table or a query: @Table or sql( … )")
			}
			if d.Detail && d.Source.Call != nil {
				c.report(d.Name.Pos, ErrNoLink, "the rows of sqlmeta do not belong to the record of the window; write grid [%s] for …", d.Name.Text)
			}
			c.source(d.Source)
		case *syntax.LetStmt:
			c.stmt(d)
		case *syntax.FuncDecl:
			for _, param := range d.Params {
				c.typ(param.Type)
				c.expr(param.Default)
			}
			if d.Result != nil {
				c.typ(*d.Result)
			}
			c.block(d.Body)
		case *syntax.RulesDecl:
			if d.In != nil {
				c.grid(*d.In)
			}
			for _, r := range d.Rules {
				c.stmt(r)
			}
		case *syntax.HandlerDecl:
			c.handler(d)
			c.block(d.Body)
		case *syntax.StartDecl:
			c.window(d.Window)
		case *syntax.LoginDecl:
			c.window(d.Window)
		}
	}
	c.idleButtons()
}

// window checks that the window has a form file.
func (c *fileCheck) window(name syntax.Name) bool {
	if _, ok := c.p.windows[strings.ToLower(name.Text)]; ok {
		return true
	}
	c.report(name.Pos, ErrUnknownWindow, "there is no window %s: the file %s.sform.xml does not exist", name.Text, name.Text)
	return false
}

// database says whether the program has a schema; it reports a missing one once for a file (ADR 0001 point 102).
func (c *fileCheck) database(pos syntax.Pos) bool {
	if c.p.schema != nil {
		return true
	}
	if !c.p.hasDatabase && !c.noDatabase {
		c.noDatabase = true
		c.report(pos, ErrNoDatabase,
			"the program has no database; name it in app.slogic: database \"file\" schema \"schema.sql\";")
	}
	return false
}

func (c *fileCheck) table(name syntax.Name) *schema.Table {
	if !c.database(name.Pos) {
		return nil
	}
	t := c.p.schema.Table(name.Text)
	if t == nil {
		c.report(name.Pos, ErrUnknownTable, "the schema has no table %s", name.Text)
	} else {
		c.p.spelling(c.f.name, name, t.Name.Text, "")
	}
	return t
}

func (c *fileCheck) typ(name syntax.Name) {
	if strings.HasPrefix(name.Text, "@") {
		c.table(syntax.Name{Text: name.Text[1:], Pos: name.Pos})
	}
}

func (c *fileCheck) source(s syntax.Source) {
	if s.Table != nil {
		c.table(*s.Table)
	}
	if s.SQL != nil {
		c.expr(s.SQL)
	}
	if s.Call != nil {
		c.expr(s.Call)
		_, rows := c.p.metaRows(s.Call)
		_, known := syntax.SQLMetaFunction(s.Call.Name.Text)
		mine := strings.EqualFold(s.Call.File.Text, syntax.SQLMeta)
		switch {
		case rows:
		case mine && (c.p.meta && !known || !c.p.meta && c.p.files[syntax.SQLMeta] == nil):
			// the call has reported it: no such function, or no line library sqlmeta;
		default:
			c.report(s.Call.Name.Pos, ErrTypeMismatch, "%s.%s gives no rows; a grid takes a table (@Name), sql( … ) or rows of sqlmeta", s.Call.File.Text, s.Call.Name.Text)
		}
	}
}

func (c *fileCheck) block(b *syntax.Block) {
	if b == nil {
		return
	}
	for i, s := range b.Stmts {
		if i > 0 {
			switch before := b.Stmts[i-1].(type) {
			case *syntax.BreakStmt:
				c.p.warn(c.f.name, before.Pos, WarnUnreachable, "the statements after break in this block never run")
			case *syntax.ContinueStmt:
				c.p.warn(c.f.name, before.Pos, WarnUnreachable, "the statements after continue in this block never run")
			}
		}
		c.stmt(s)
	}
}

func (c *fileCheck) stmt(s syntax.Stmt) {
	switch s := s.(type) {
	case *syntax.Block:
		c.block(s)
	case *syntax.LetStmt:
		if s.Type != nil {
			c.typ(*s.Type)
		}
		c.expr(s.Value)
	case *syntax.AssignStmt:
		if m, ok := s.Target.(*syntax.MemberExpr); ok {
			c.property(m, true)
		} else {
			c.expr(s.Target)
		}
		c.expr(s.Value)
	case *syntax.IfStmt:
		c.expr(s.Cond)
		c.block(s.Then)
		if s.Else != nil {
			c.stmt(s.Else)
		}
	case *syntax.ForStmt:
		if !c.controlsOf(s.In) {
			c.expr(s.In)
		}
		c.block(s.Body)
	case *syntax.CountStmt:
		c.expr(s.From)
		c.expr(s.To)
		c.expr(s.Step)
		c.block(s.Body)
	case *syntax.AddStmt:
		c.expr(s.Value)
		c.expr(s.Target)
	case *syntax.WhileStmt:
		c.expr(s.Cond)
		c.block(s.Body)
	case *syntax.ReturnStmt:
		c.expr(s.Value)
	case *syntax.FailStmt:
		c.expr(s.Field)
		c.expr(s.Message)
	case *syntax.LogStmt:
		c.expr(s.Message)
	case *syntax.MessageStmt:
		for _, text := range []*syntax.StringLit{s.Text, s.Title, s.OK} {
			if text != nil {
				c.expr(text)
			}
		}
	case *syntax.CloseStmt:
		c.expr(s.Value)
	case *syntax.LoginStmt:
		c.expr(s.Key)
		c.expr(s.Name)
	case *syntax.ActionStmt:
		if d := c.f.form(); d == nil {
			c.report(s.Pos, ErrNoRecord, "%s works on the record of a window, so it stands only in the file of a window", s.Action)
		} else if s.Action != "cancel" && (d.Source == nil || d.Source.Table == nil) {
			c.report(s.Pos, ErrNoRecord, "%s needs a window of one record: form [%s] for @Table;", s.Action, d.Name.Text)
		}
	case *syntax.FillStmt:
		c.expr(s.Target)
		c.expr(s.Source)
	case *syntax.ExprStmt:
		c.expr(s.X)
	}
}

func (c *fileCheck) exprs(list []syntax.Expr) {
	for _, x := range list {
		c.expr(x)
	}
}

func (c *fileCheck) expr(x syntax.Expr) {
	switch x := x.(type) {
	case *syntax.StringLit:
		if x == nil {
			return
		}
		for _, part := range x.Parts {
			c.expr(part.Expr)
		}
	case *syntax.TableRef:
		c.exprs(x.Key)
		if t := c.table(x.Name); t != nil {
			c.keyCount(x.Name.Pos, "@"+t.Name.Text, t, len(x.Key))
		}
	case *syntax.CallExpr:
		c.exprs(x.Args)
		c.call(x)
	case *syntax.SQLExpr:
		if x.Query != nil && c.database(x.Pos) {
			(&queryCheck{c: c}).query(x.Query, nil)
		}
		for _, ref := range sqlValues(x.Query) {
			c.expr(ref)
		}
	case *syntax.AskExpr:
		for _, s := range []*syntax.StringLit{x.Text, x.Title, x.Yes, x.No, x.Cancel} {
			if s != nil {
				c.expr(s)
			}
		}
	case *syntax.OpenExpr:
		c.exprs(x.Args)
		c.block(x.Body)
		if c.window(x.Window) {
			c.openKey(x)
		}
	case *syntax.NewExpr:
		c.block(x.Body)
		c.window(x.Window)
	case *syntax.CondExpr:
		c.expr(x.Cond)
		c.expr(x.Then)
		c.expr(x.Else)
	case *syntax.UnaryExpr:
		c.expr(x.X)
	case *syntax.BinaryExpr:
		c.expr(x.X)
		c.expr(x.Y)
	case *syntax.FormRef:
		c.control(x.Name)
	case *syntax.MemberExpr:
		c.property(x, false)
	case *syntax.IndexExpr:
		c.expr(x.X)
		c.expr(x.Index)
	case *syntax.ParenExpr:
		c.expr(x.X)
	}
}

func (c *fileCheck) keyCount(pos syntax.Pos, what string, t *schema.Table, n int) {
	switch {
	case len(t.PrimaryKey) == 0:
		c.report(pos, ErrKeyCount, "table %s has no primary key, so %s(…) cannot name a row", t.Name.Text, what)
	case len(t.PrimaryKey) != n:
		var cols []string
		for _, col := range t.PrimaryKey {
			cols = append(cols, col.Name.Text)
		}
		c.report(pos, ErrKeyCount, "%s(…) takes the key of %s (%s): %d %s, found %d", what, t.Name.Text,
			strings.Join(cols, ", "), len(cols), plural(len(cols), "value"), n)
	}
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// openKey checks the parentheses after open: they hold the key of the window's record and nothing more (ADR 0001 points
// 103 and 104).
func (c *fileCheck) openKey(x *syntax.OpenExpr) {
	if len(x.Args) == 0 {
		return
	}
	var form *syntax.FormDecl
	if f := c.p.files[strings.ToLower(x.Window.Text)]; f != nil {
		form = f.form()
	}
	if form == nil || form.Source == nil || form.Source.Table == nil {
		c.report(x.Window.Pos, ErrKeyCount,
			"window %s shows no record of a table, so open [%s] takes no key; values for the window go in a block: as $w { … }",
			x.Window.Text, x.Window.Text)
		return
	}
	if c.p.schema == nil {
		return
	}
	if t := c.p.schema.Table(form.Source.Table.Text); t != nil {
		c.keyCount(x.Window.Pos, "open ["+x.Window.Text+"]", t, len(x.Args))
	}
}

// call checks that the function exists and gets the right number of values.
func (c *fileCheck) call(x *syntax.CallExpr) {
	name := strings.ToLower(x.Name.Text)
	var fn *syntax.FuncDecl
	switch {
	case c.p.isMeta(x):
		c.metaCall(x)
		return
	case x.File != nil:
		if lib := c.p.library(x.File.Text); lib != nil {
			c.p.spelling(c.f.name, *x.File, lib.Name, "")
			sig := lib.Function(x.Name.Text)
			if sig == nil {
				c.report(x.Name.Pos, ErrUnknownFunction, "the library %s has no function %s", lib.Name, x.Name.Text)
				return
			}
			c.p.spelling(c.f.name, x.Name, sig.Name, "")
			if n := len(x.Args); n != len(sig.Params) {
				c.report(x.Name.Pos, ErrArgCount, "%s takes %d %s, found %d", x.Name.Text, len(sig.Params), plural(len(sig.Params), "value"), n)
			}
			return
		}
		file := c.p.files[strings.ToLower(x.File.Text)]
		if file == nil || file.tree.Kind != syntax.SharedFile {
			if c.p.declared[strings.ToLower(x.File.Text)] {
				return // the library is not in this tool: reported at library …;
			}
			if lib := c.p.available.Library(x.File.Text); lib != nil && file == nil {
				c.report(x.File.Pos, ErrUnknownFunction, "%s is a library the program does not name; write library %s; in app.slogic", x.File.Text, lib.Name)
				return
			}
			if strings.EqualFold(x.File.Text, syntax.SQLMeta) && file == nil {
				c.report(x.File.Pos, ErrUnknownFunction, "sqlmeta reads the structure of the database, and the program does not say so; write library sqlmeta; in app.slogic")
				return
			}
			c.report(x.File.Pos, ErrUnknownFunction, "there is no file of shared functions %s.slogic", x.File.Text)
			return
		}
		if fn = file.funcs[name]; fn == nil {
			c.report(x.Name.Pos, ErrUnknownFunction, "%s has no function %s", file.name, x.Name.Text)
			return
		}
		c.p.spelling(c.f.name, x.Name, fn.Name.Text, "")
	case c.f.funcs[name] != nil && !x.Builtin:
		fn = c.f.funcs[name]
		c.p.spelling(c.f.name, x.Name, fn.Name.Text, "")
	default:
		builtin, ok := codeFunction(name)
		if !ok {
			c.report(x.Name.Pos, ErrUnknownFunction, "there is no function %s", x.Name.Text)
			return
		}
		if n := len(x.Args); n < builtin.MinArgs || builtin.MaxArgs >= 0 && n > builtin.MaxArgs {
			c.report(x.Name.Pos, ErrArgCount, "%s is called with %d %s", x.Name.Text, n, plural(n, "value"))
		}
		return
	}
	min := 0
	for _, param := range fn.Params {
		if param.Default == nil {
			min++
		}
	}
	if n := len(x.Args); n < min || n > len(fn.Params) {
		c.report(x.Name.Pos, ErrArgCount, "%s takes %d %s, found %d", x.Name.Text, len(fn.Params),
			plural(len(fn.Params), "value"), n)
	}
}
