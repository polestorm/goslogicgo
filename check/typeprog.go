package check

import (
	"sort"
	"strings"

	"github.com/polestorm/goslogicgo/syntax"
)

// newFileCheck prepares the check of a file together with the form of its window.
func (p *program) newFileCheck(f *sourceFile) *fileCheck {
	c := &fileCheck{p: p, f: f}
	if d := f.form(); d != nil && p.forms != nil {
		c.form = p.forms[strings.ToLower(d.Name.Text)]
	}
	return c
}

// function finds the author's function that the expression calls, and the file it stands in; nil for a built-in
// function and for an unknown one (the check of names reports that one).
func (p *program) function(from *sourceFile, x *syntax.CallExpr) (*sourceFile, *syntax.FuncDecl) {
	name := strings.ToLower(x.Name.Text)
	if x.File != nil {
		file := p.files[strings.ToLower(x.File.Text)]
		if file == nil || file.tree.Kind != syntax.SharedFile {
			return nil, nil
		}
		return file, file.funcs[name]
	}
	if x.Builtin {
		return from, nil
	}
	return from, from.funcs[name]
}

// effect says what a function does besides giving a value (ADR 0001 point 133).
type effect struct{ writes, waits bool }

// effects works out the effects of a function together with the functions it calls; a function that calls itself adds
// nothing.
func (p *program) effects(file *sourceFile, fn *syntax.FuncDecl) effect {
	if e, ok := p.effectOf[fn]; ok {
		return e
	}
	if p.effectOf == nil {
		p.effectOf = map[*syntax.FuncDecl]effect{}
	}
	p.effectOf[fn] = effect{}
	var e effect
	var stmt func(s syntax.Stmt)
	var expr func(x syntax.Expr)
	block := func(b *syntax.Block) {
		if b != nil {
			for _, s := range b.Stmts {
				stmt(s)
			}
		}
	}
	expr = func(x syntax.Expr) {
		for _, sub := range children(x) {
			expr(sub)
		}
		switch x := x.(type) {
		case *syntax.CallExpr:
			if f, called := p.function(file, x); called != nil {
				sub := p.effects(f, called)
				e.writes, e.waits = e.writes || sub.writes, e.waits || sub.waits
			}
		case *syntax.SQLExpr:
			if x.Verb != "" && x.Verb != "select" {
				e.writes = true
			}
			for _, v := range sqlValues(x.Query) {
				expr(v)
			}
		case *syntax.AskExpr:
			e.waits = true
		case *syntax.OpenExpr:
			e.waits = true
			block(x.Body)
		case *syntax.NewExpr:
			e.waits = true
			block(x.Body)
		}
	}
	stmt = func(s syntax.Stmt) {
		switch s := s.(type) {
		case *syntax.Block:
			block(s)
		case *syntax.LetStmt:
			expr(s.Value)
		case *syntax.AssignStmt:
			expr(s.Target)
			expr(s.Value)
		case *syntax.IfStmt:
			expr(s.Cond)
			block(s.Then)
			if s.Else != nil {
				stmt(s.Else)
			}
		case *syntax.ForStmt:
			expr(s.In)
			block(s.Body)
		case *syntax.CountStmt:
			expr(s.From)
			expr(s.To)
			expr(s.Step)
			block(s.Body)
		case *syntax.AddStmt:
			expr(s.Value)
			expr(s.Target)
		case *syntax.WhileStmt:
			expr(s.Cond)
			block(s.Body)
		case *syntax.ReturnStmt:
			expr(s.Value)
		case *syntax.FailStmt:
			expr(s.Message)
		case *syntax.LogStmt:
			expr(s.Message)
		case *syntax.MessageStmt:
			for _, text := range []*syntax.StringLit{s.Text, s.Title, s.OK} {
				if text != nil {
					expr(text)
				}
			}
		case *syntax.CloseStmt:
			expr(s.Value)
		case *syntax.LoginStmt:
			expr(s.Key)
			expr(s.Name)
		case *syntax.ActionStmt:
			if s.Action == "save" || s.Action == "delete" {
				e.writes = true
			}
		case *syntax.FillStmt:
			expr(s.Target)
			expr(s.Source)
		case *syntax.ExprStmt:
			expr(s.X)
		}
	}
	block(fn.Body)
	p.effectOf[fn] = e
	return e
}

// windowResult: the type a window closes with (point 116); worked out by a silent pass over the file of the window.
func (p *program) windowResult(name string) typ {
	key := strings.ToLower(name)
	if v, ok := p.results[key]; ok {
		return v
	}
	if p.results == nil {
		p.results = map[string]typ{}
	}
	p.results[key] = typ{} // windows that open each other do not make the check loop
	f := p.files[key]
	if f == nil || f.form() == nil {
		return typ{}
	}
	t := &typeCheck{c: p.newFileCheck(f), silent: true}
	t.run()
	var out typ
	for _, v := range t.closes {
		out = join(out, v)
	}
	p.results[key] = out
	return out
}

// windowField: the type of a field or a column of another window, set in the block as $w { … } (point 104).
func (p *program) windowField(t *typeCheck, win string, name syntax.Name) typ {
	f := p.files[win]
	complete := p.forms != nil
	if f != nil {
		if d := f.form(); d != nil && d.Source != nil {
			table := t.tableOf(d.Source.Table)
			if table == nil {
				complete = false
			} else if col := table.Column(name.Text); col != nil {
				return schemaType(col.Type)
			}
		}
	}
	if form := p.forms[win]; form != nil {
		if ctl := form.Control(name.Text); ctl != nil {
			if k, _ := form.Kind(ctl.Kind); !k.Value {
				return typ{k: kControl}
			}
			return controlType(ctl)
		}
	} else {
		complete = false
	}
	if complete {
		t.report(name.Pos, ErrUnknownControl, "window %s has no field or column %s", p.windows[win][:len(p.windows[win])-len(".sform.xml")], name.Text)
	}
	return typ{}
}

// ruleKey: the property that an assignment sets: [x].value or [x].attribute; an empty text for other targets.
func ruleKey(target syntax.Expr) string {
	switch x := target.(type) {
	case *syntax.FormRef:
		return "[" + strings.ToLower(x.Name.Text) + "].value"
	case *syntax.MemberExpr:
		if ref, ok := x.X.(*syntax.FormRef); ok && !x.Name.Quoted && x.Origin == "" {
			return "[" + strings.ToLower(ref.Name.Text) + "]." + strings.ToLower(x.Name.Text)
		}
	}
	return ""
}

// children: the expressions that stand directly inside x, for the notations that only combine other expressions: a text
// with insertions, a record by key, a call, a condition, an operation, a name after a dot, an index, parentheses. Every
// pass over expressions takes them from here, so that none leaves out one of these notations. A query, a question and a
// window have their own rules in every pass, so they are not here.
func children(x syntax.Expr) []syntax.Expr {
	var out []syntax.Expr
	add := func(list ...syntax.Expr) {
		for _, e := range list {
			if e != nil {
				out = append(out, e)
			}
		}
	}
	switch x := x.(type) {
	case *syntax.StringLit:
		if x != nil {
			for _, part := range x.Parts {
				add(part.Expr)
			}
		}
	case *syntax.TableRef:
		add(x.Key...)
	case *syntax.CallExpr:
		add(x.Args...)
	case *syntax.CondExpr:
		add(x.Cond, x.Then, x.Else)
	case *syntax.UnaryExpr:
		add(x.X)
	case *syntax.BinaryExpr:
		add(x.X, x.Y)
	case *syntax.MemberExpr:
		add(x.X)
	case *syntax.IndexExpr:
		add(x.X, x.Index)
	case *syntax.ParenExpr:
		add(x.X)
	}
	return out
}

// ruleReads collects the properties that an expression reads; row is the name of the row of a grid rule (or empty).
func ruleReads(x syntax.Expr, grid, row string, out map[string]bool) {
	switch x := x.(type) {
	case *syntax.FormRef:
		out["["+strings.ToLower(x.Name.Text)+"].value"] = true
	case *syntax.SQLExpr:
		// the fields used in the query of a rule are its dependencies too
		for _, ref := range x.Refs {
			if ref.Form {
				out["["+strings.ToLower(ref.Name.Text)+"].value"] = true
			}
		}
	case *syntax.MemberExpr:
		word := strings.ToLower(x.Name.Text)
		switch inner := x.X.(type) {
		case *syntax.FormRef:
			if !x.Name.Quoted && x.Origin == "" && !languageWords[word] {
				out["["+strings.ToLower(inner.Name.Text)+"]."+word] = true
				return
			}
		case *syntax.VarRef:
			if row != "" && strings.EqualFold(inner.Name.Text, row) {
				out[grid+"|"+word] = true
				return
			}
		}
		ruleReads(x.X, grid, row, out)
	default:
		for _, sub := range children(x) {
			ruleReads(sub, grid, row, out)
		}
	}
}

// ruleTraits: whether a rule reads the database, and whether it reads something that cannot be named as a property of a
// control (a variable, the record of the window, a function of the program); the machine counts such a rule after every
// event.
func (t *typeCheck) ruleTraits(x syntax.Expr) (database, always bool) {
	var walk func(x syntax.Expr)
	walk = func(x syntax.Expr) {
		switch x := x.(type) {
		case nil, *syntax.FormRef:
		case *syntax.StringLit, *syntax.CondExpr, *syntax.UnaryExpr, *syntax.BinaryExpr, *syntax.ParenExpr,
			*syntax.MemberExpr, *syntax.IndexExpr:
			for _, sub := range children(x) {
				walk(sub)
			}
		case *syntax.SQLExpr:
			database = true
			for _, ref := range x.Refs {
				if !ref.Form {
					always = true
				}
			}
		case *syntax.TableRef:
			database = true
			for _, sub := range children(x) {
				walk(sub)
			}
		case *syntax.CallExpr:
			if _, fn := t.c.p.function(t.c.f, x); fn != nil {
				always = true
			}
			database = database || t.c.p.isMeta(x)
			for _, sub := range children(x) {
				walk(sub)
			}
		case *syntax.VarRef:
			always = true
		default:
			// literals depend on nothing; any other notation, unknown here, is counted with caution
			switch x.(type) {
			case *syntax.NumberLit, *syntax.BoolLit, *syntax.NullLit:
			default:
				always = true
			}
		}
	}
	walk(x)
	return database, always
}

// hasQuery: the expression asks the database or opens a window; a rule must not do that (point 52).
func hasQuery(x syntax.Expr) (syntax.Pos, bool) {
	var pos syntax.Pos
	found := false
	var walk func(x syntax.Expr)
	walk = func(x syntax.Expr) {
		if found {
			return
		}
		switch x := x.(type) {
		case *syntax.SQLExpr:
			// a rule may read the database (point 136); it must not change it
			if x.Verb != "" && x.Verb != "select" {
				pos, found = x.Pos, true
			}
		case *syntax.AskExpr:
			pos, found = x.Pos, true
		case *syntax.OpenExpr:
			pos, found = x.Pos, true
		case *syntax.NewExpr:
			pos, found = x.Pos, true
		default:
			for _, sub := range children(x) {
				walk(sub)
			}
		}
	}
	walk(x)
	return pos, found
}

// collectRules records which properties are set by rules, and reports two rules for one property (point 58).
func (t *typeCheck) collectRules() {
	t.reads = map[string]map[string]bool{}
	t.shown = map[string]string{}
	for _, d := range t.c.f.tree.Decls {
		rules, ok := d.(*syntax.RulesDecl)
		if !ok {
			continue
		}
		grid, row := "", ""
		if rules.In != nil && rules.Row != nil {
			grid, row = strings.ToLower(rules.In.Text), rules.Row.Text
		}
		for _, r := range rules.Rules {
			key, shown := ruleKey(r.Target), ""
			if m, ok := r.Target.(*syntax.MemberExpr); ok && key == "" && row != "" {
				if v, isVar := m.X.(*syntax.VarRef); isVar && strings.EqualFold(v.Name.Text, row) {
					key = grid + "|" + strings.ToLower(m.Name.Text)
				}
			}
			if key == "" {
				continue
			}
			switch target := r.Target.(type) {
			case *syntax.FormRef:
				shown = "[" + target.Name.Text + "]"
			case *syntax.MemberExpr:
				shown = describeTarget(target)
			}
			if _, dup := t.rules[key]; dup {
				t.report(exprPos(r.Target), ErrRuleDuplicate, "%s has two rules; one property takes one rule", shown)
				continue
			}
			t.rules[key] = exprPos(r.Target)
			t.shown[key] = shown
			reads := map[string]bool{}
			ruleReads(r.Value, grid, row, reads)
			t.reads[key] = reads
			if rules.In == nil && !t.silent {
				info := Rule{Target: key}
				for read := range reads {
					info.Reads = append(info.Reads, read)
				}
				sort.Strings(info.Reads)
				info.Database, info.Always = t.ruleTraits(r.Value)
				if t.c.p.rules == nil {
					t.c.p.rules = map[*syntax.AssignStmt]Rule{}
				}
				t.c.p.rules[r] = info
			}
		}
	}
}

// rule checks one rule: the type of the value and that there is no query.
func (t *typeCheck) rule(d *syntax.RulesDecl, r *syntax.AssignStmt) {
	to, what := t.target(r.Target)
	t.inRule = true
	t.assign(exprPos(r.Value), to, t.value(r.Value), what)
	t.inRule = false
	t.readonlyTarget(d, r)
	if pos, found := hasQuery(r.Value); found {
		t.report(pos, ErrRuleQuery, "a rule can read the database, and cannot change it, open a window or ask")
	}
}

// ruleCycles reports rules that depend on each other in a circle, every circle once, with all the rules on the way
// (point 58).
func (t *typeCheck) ruleCycles() {
	var keys []string
	for key := range t.rules {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return t.rules[keys[i]].Offset < t.rules[keys[j]].Offset })
	state := map[string]int{} // 1: on the way, 2: checked
	var path []string
	var visit func(key string)
	visit = func(key string) {
		state[key] = 1
		path = append(path, key)
		var next []string
		for dep := range t.reads[key] {
			if _, ruled := t.rules[dep]; ruled {
				next = append(next, dep)
			}
		}
		sort.Strings(next)
		for _, dep := range next {
			switch state[dep] {
			case 0:
				visit(dep)
			case 1:
				var names []string
				at := len(path) - 1
				for at > 0 && path[at] != dep {
					at--
				}
				for _, k := range path[at:] {
					names = append(names, t.shown[k])
				}
				names = append(names, t.shown[dep])
				t.report(t.rules[dep], ErrRuleCycle, "rules depend on each other in a circle: %s", strings.Join(names, " → "))
			}
		}
		path = path[:len(path)-1]
		state[key] = 2
	}
	for _, key := range keys {
		if state[key] == 0 {
			visit(key)
		}
	}
}

// userKey: the type of the key of the person signed in, that is user.id (point 150). The login statement gives it; all
// login statements of the program must give the same type. Worked out by a silent pass over the files that have login.
func (p *program) userKey() typ {
	if p.userKeyDone {
		return p.userKeyType
	}
	p.userKeyDone = true // a file with login that itself reads user.id does not make the check loop
	var out typ
	for _, f := range p.order {
		if !hasLogin(f.tree) {
			continue
		}
		t := &typeCheck{c: p.newFileCheck(f), silent: true}
		t.run()
		for _, v := range t.logins {
			out = join(out, v)
		}
	}
	p.userKeyType = out
	return out
}

// hasLogin: the file contains a login statement (looked for in the tree, without checking types).
func hasLogin(tree *syntax.File) bool {
	found := false
	var block func(b *syntax.Block)
	block = func(b *syntax.Block) {
		if b == nil {
			return
		}
		for _, s := range b.Stmts {
			switch s := s.(type) {
			case *syntax.LoginStmt:
				found = true
			case *syntax.Block:
				block(s)
			case *syntax.IfStmt:
				block(s.Then)
				if s.Else != nil {
					block(&syntax.Block{Stmts: []syntax.Stmt{s.Else}})
				}
			case *syntax.ForStmt:
				block(s.Body)
			case *syntax.CountStmt:
				block(s.Body)
			case *syntax.WhileStmt:
				block(s.Body)
			}
		}
	}
	for _, d := range tree.Decls {
		switch d := d.(type) {
		case *syntax.FuncDecl:
			block(d.Body)
		case *syntax.HandlerDecl:
			block(d.Body)
		}
	}
	return found
}
