package check

import (
	"sort"
	"strings"

	"github.com/polestorm/goslogicgo/syntax"
)

// newFileCheck przygotowuje sprawdzanie pliku razem z formularzem jego okna.
func (p *program) newFileCheck(f *sourceFile) *fileCheck {
	c := &fileCheck{p: p, f: f}
	if d := f.form(); d != nil && p.forms != nil {
		c.form = p.forms[strings.ToLower(d.Name.Text)]
	}
	return c
}

// function znajduje funkcję autora, którą woła wyrażenie, i plik, w którym stoi; nil dla funkcji wbudowanej
// i dla nieznanej (tę zgłasza sprawdzanie nazw).
func (p *program) function(from *sourceFile, x *syntax.CallExpr) (*sourceFile, *syntax.FuncDecl) {
	name := strings.ToLower(x.Name.Text)
	if x.File != nil {
		file := p.files[strings.ToLower(x.File.Text)]
		if file == nil || file.tree.Kind != syntax.SharedFile {
			return nil, nil
		}
		return file, file.funcs[name]
	}
	return from, from.funcs[name]
}

// effect mówi, co funkcja robi poza oddaniem wartości (ADR 0001 pkt 133).
type effect struct{ writes, waits bool }

// effects liczy skutki funkcji razem z funkcjami, które woła; funkcja wołająca siebie nie dodaje nic.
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
		switch x := x.(type) {
		case *syntax.StringLit:
			if x != nil {
				for _, part := range x.Parts {
					expr(part.Expr)
				}
			}
		case *syntax.TableRef:
			for _, k := range x.Key {
				expr(k)
			}
		case *syntax.CallExpr:
			for _, a := range x.Args {
				expr(a)
			}
			if f, called := p.function(file, x); called != nil {
				sub := p.effects(f, called)
				e.writes, e.waits = e.writes || sub.writes, e.waits || sub.waits
			}
		case *syntax.SQLExpr:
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
		case *syntax.CondExpr:
			expr(x.Cond)
			expr(x.Then)
			expr(x.Else)
		case *syntax.UnaryExpr:
			expr(x.X)
		case *syntax.BinaryExpr:
			expr(x.X)
			expr(x.Y)
		case *syntax.MemberExpr:
			expr(x.X)
		case *syntax.IndexExpr:
			expr(x.X)
			expr(x.Index)
		case *syntax.ParenExpr:
			expr(x.X)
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
			switch x := s.X.(type) {
			case *syntax.SQLExpr:
				if x.Verb != "" && x.Verb != "select" {
					e.writes = true
				}
				expr(x)
			default:
				expr(s.X)
			}
		}
	}
	block(fn.Body)
	p.effectOf[fn] = e
	return e
}

// windowResult: typ, z którym okno się zamyka (pkt 116); liczony cichym przebiegiem po pliku okna.
func (p *program) windowResult(name string) typ {
	key := strings.ToLower(name)
	if v, ok := p.results[key]; ok {
		return v
	}
	if p.results == nil {
		p.results = map[string]typ{}
	}
	p.results[key] = typ{} // okna otwierające się nawzajem nie pętlą sprawdzania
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

// windowField: typ pola albo kolumny innego okna, ustawianej w bloku as $w { … } (pkt 104).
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

// ruleKey: właściwość, którą ustala przypisanie: [x].value albo [x].atrybut; pusty tekst dla innych celów.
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

// ruleReads zbiera właściwości, które wyrażenie czyta; row to nazwa wiersza reguły siatki (albo pusta).
func ruleReads(x syntax.Expr, grid, row string, out map[string]bool) {
	switch x := x.(type) {
	case *syntax.StringLit:
		if x != nil {
			for _, part := range x.Parts {
				ruleReads(part.Expr, grid, row, out)
			}
		}
	case *syntax.FormRef:
		out["["+strings.ToLower(x.Name.Text)+"].value"] = true
	case *syntax.SQLExpr:
		// pola użyte w zapytaniu reguły to też jej zależności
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
	case *syntax.CallExpr:
		for _, a := range x.Args {
			ruleReads(a, grid, row, out)
		}
	case *syntax.CondExpr:
		ruleReads(x.Cond, grid, row, out)
		ruleReads(x.Then, grid, row, out)
		ruleReads(x.Else, grid, row, out)
	case *syntax.UnaryExpr:
		ruleReads(x.X, grid, row, out)
	case *syntax.BinaryExpr:
		ruleReads(x.X, grid, row, out)
		ruleReads(x.Y, grid, row, out)
	case *syntax.IndexExpr:
		ruleReads(x.X, grid, row, out)
		ruleReads(x.Index, grid, row, out)
	case *syntax.ParenExpr:
		ruleReads(x.X, grid, row, out)
	}
}

// ruleTraits: czy reguła czyta bazę i czy czyta coś, czego nie da się nazwać właściwością kontrolki
// (zmienną, rekord okna, funkcję programu); taką regułę maszyna liczy po każdym zdarzeniu.
func (t *typeCheck) ruleTraits(x syntax.Expr) (database, always bool) {
	var walk func(x syntax.Expr)
	walk = func(x syntax.Expr) {
		switch x := x.(type) {
		case nil, *syntax.FormRef:
		case *syntax.StringLit:
			if x != nil {
				for _, part := range x.Parts {
					if part.Expr != nil {
						walk(part.Expr)
					}
				}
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
			for _, k := range x.Key {
				walk(k)
			}
		case *syntax.CallExpr:
			if _, fn := t.c.p.function(t.c.f, x); fn != nil {
				always = true
			}
			for _, a := range x.Args {
				walk(a)
			}
		case *syntax.CondExpr:
			walk(x.Cond)
			walk(x.Then)
			walk(x.Else)
		case *syntax.UnaryExpr:
			walk(x.X)
		case *syntax.BinaryExpr:
			walk(x.X)
			walk(x.Y)
		case *syntax.ParenExpr:
			walk(x.X)
		case *syntax.MemberExpr:
			walk(x.X)
		case *syntax.IndexExpr:
			walk(x.X)
			walk(x.Index)
		case *syntax.VarRef:
			always = true
		default:
			// literały nie zależą od niczego; każdy inny, nieznany tu zapis liczymy ostrożnie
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

// hasQuery: wyrażenie sięga do bazy albo otwiera okno; reguła tego nie może (pkt 52).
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
			// reguła może czytać bazę (pkt 136); zmieniać jej nie może
			if x.Verb != "" && x.Verb != "select" {
				pos, found = x.Pos, true
			}
		case *syntax.AskExpr:
			pos, found = x.Pos, true
		case *syntax.OpenExpr:
			pos, found = x.Pos, true
		case *syntax.NewExpr:
			pos, found = x.Pos, true
		case *syntax.StringLit:
			if x != nil {
				for _, part := range x.Parts {
					walk(part.Expr)
				}
			}
		case *syntax.CallExpr:
			for _, a := range x.Args {
				walk(a)
			}
		case *syntax.CondExpr:
			walk(x.Cond)
			walk(x.Then)
			walk(x.Else)
		case *syntax.UnaryExpr:
			walk(x.X)
		case *syntax.BinaryExpr:
			walk(x.X)
			walk(x.Y)
		case *syntax.MemberExpr:
			walk(x.X)
		case *syntax.IndexExpr:
			walk(x.X)
			walk(x.Index)
		case *syntax.ParenExpr:
			walk(x.X)
		}
	}
	walk(x)
	return pos, found
}

// collectRules zapisuje, które właściwości ustalają reguły, i zgłasza dwie reguły dla jednej (pkt 58).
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

// rule sprawdza jedną regułę: typ wartości i brak zapytania.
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

// ruleCycles zgłasza reguły zależne w kółko, każde koło raz, ze wszystkimi regułami po drodze (pkt 58).
func (t *typeCheck) ruleCycles() {
	var keys []string
	for key := range t.rules {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return t.rules[keys[i]].Offset < t.rules[keys[j]].Offset })
	state := map[string]int{} // 1: w drodze, 2: sprawdzona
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

// userKey: typ klucza zalogowanej osoby, czyli user.id (pkt 150). Daje go polecenie login; wszystkie polecenia
// programu muszą podawać ten sam typ. Liczony cichym przebiegiem po plikach, które mają login.
func (p *program) userKey() typ {
	if p.userKeyDone {
		return p.userKeyType
	}
	p.userKeyDone = true // plik z login, który sam czyta user.id, nie pętli sprawdzania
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

// hasLogin: plik zawiera polecenie login (szukane po drzewie, bez sprawdzania typów).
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
