package check

import (
	"sort"
	"strings"

	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/syntax"
)

// languageWords to słowa języka po kropce (ADR 0001 pkt 131); nazwę danych o takim brzmieniu pisze się
// w cudzysłowie.
var languageWords = map[string]bool{"isset": true, "isempty": true, "old": true, "changed": true, "value": true, "count": true}

// loadForms czyta pliki formularzy programu, gdy wywołujący podał czytnik.
func (p *program) loadForms(read form.Reader) {
	if read == nil {
		return
	}
	p.forms = map[string]*form.Form{}
	var names []string
	for name := range p.windows {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		file := p.windows[name]
		src, err := readFile(p.dir, file)
		if err == nil {
			var f *form.Form
			if f, err = read(file, src); err == nil {
				p.forms[name] = f
				continue
			}
		}
		p.report(file, syntax.Pos{Line: 1, Col: 1}, ErrFormFile, "the form file cannot be read: %v", err)
	}
}

// The files that may hold the values filling a form (Loaded.FormFill).
const (
	FormFillData = "sdata" // the file Window.sdata.xml next to the form file
	FormFillForm = "sform" // the form file itself
)

// checkFormFill wskazuje formularz, który trzyma wartości w innym pliku, niż mówi program (ADR 0001 pkt 160).
// Plik obok formularza widać zawsze; wartości w samym formularzu tylko wtedy, gdy formularze są czytane.
func (p *program) checkFormFill() {
	var names []string
	for name := range p.windows {
		names = append(names, name)
	}
	sort.Strings(names)
	start := syntax.Pos{Line: 1, Col: 1}
	for _, name := range names {
		file := p.windows[name]
		if data, ok := p.fillFiles[name]; ok && p.formFill == FormFillForm {
			p.report(data, start, ErrFormFill, "the program keeps the values of its forms in the form files (formfillfile sform), and %s has them in this file", file)
		}
		if f := p.forms[name]; f != nil && f.Filled && p.formFill == FormFillData {
			p.report(file, start, ErrFormFill, "the program keeps the values of its forms in files like %s.sdata.xml, and this form holds its own", strings.TrimSuffix(file, file[len(file)-len(".sform.xml"):]))
		}
	}
}

// control znajduje kontrolkę okna. Zwraca nil także wtedy, gdy formularzy nie czytamy albo gdy nazwa oznacza
// samo okno; brak kontrolki zgłasza.
func (c *fileCheck) control(name syntax.Name) *form.Control {
	if c.p.forms == nil {
		return nil
	}
	if c.form == nil {
		if c.f.form() == nil && !c.noForm {
			c.noForm = true
			c.report(name.Pos, ErrUnknownControl, "[%s]: only the file of a window knows the controls of a form", name.Text)
		}
		return nil
	}
	if strings.EqualFold(name.Text, c.form.Name) {
		return nil
	}
	ctl := c.form.Control(name.Text)
	if ctl == nil {
		c.report(name.Pos, ErrUnknownControl, "the form %s has no control %s", c.form.Name, name.Text)
	} else {
		c.p.spelling(c.f.name, name, ctl.Name, "")
	}
	return ctl
}

// grid sprawdza, że nazwa oznacza kontrolkę z wierszami (siatkę).
func (c *fileCheck) grid(name syntax.Name) {
	ctl := c.control(name)
	if ctl == nil {
		return
	}
	if k, _ := c.form.Kind(ctl.Kind); !k.Rows {
		c.report(name.Pos, ErrNotAGrid, "[%s] (%s) has no rows; rows belong to a grid", ctl.Name, ctl.Kind)
	}
}

// handler sprawdza, do czego podłączony jest blok on, before albo after.
func (c *fileCheck) handler(d *syntax.HandlerDecl) {
	if c.p.forms == nil {
		return
	}
	if d.When != "on" {
		// czynności na danych: bez „in” dotyczą rekordu okna, z „in” wierszy siatki
		if d.In != nil {
			c.grid(d.In.Name)
		}
		return
	}
	if d.In == nil {
		if c.form == nil {
			return
		}
		for name, k := range c.form.Kinds {
			if k.Window && !form.Has(k.Events, d.Event.Text) {
				c.report(d.Event.Pos, ErrUnknownEvent, "a %s raises no event %s (it raises: %s)", name, d.Event.Text, strings.Join(k.Events, ", "))
			}
		}
		return
	}
	ctl := c.control(d.In.Name)
	switch {
	case d.In.All:
	case d.In.Kind != nil:
		if c.form == nil {
			return
		}
		if k, ok := c.kind(*d.In.Kind); ok && !form.Has(k.Events, d.Event.Text) {
			c.report(d.Event.Pos, ErrUnknownEvent, "a %s raises no event %s (it raises: %s)", d.In.Kind.Text, d.Event.Text, strings.Join(k.Events, ", "))
		}
	case ctl != nil:
		if k, _ := c.form.Kind(ctl.Kind); !form.Has(k.Events, d.Event.Text) {
			c.report(d.Event.Pos, ErrUnknownEvent, "[%s] (%s) raises no event %s (it raises: %s)",
				ctl.Name, ctl.Kind, d.Event.Text, strings.Join(k.Events, ", "))
		}
	}
}

// kind sprawdza rodzaj kontrolki w zapisie [Kontener].rodzaj.
func (c *fileCheck) kind(name syntax.Name) (form.Kind, bool) {
	k, ok := c.form.Kind(name.Text)
	if !ok {
		c.report(name.Pos, ErrUnknownKind, "the form has no kind of control %q", name.Text)
	}
	return k, ok
}

// controlsOf rozpoznaje źródło pętli po kontrolkach: [Kontener].rodzaj albo [Kontener].* (pkt 107).
func (c *fileCheck) controlsOf(x syntax.Expr) bool {
	m, ok := x.(*syntax.MemberExpr)
	if !ok || m.Origin != "" || m.Name.Quoted {
		return false
	}
	ref, ok := m.X.(*syntax.FormRef)
	if !ok {
		return false
	}
	if m.Name.Text != "*" {
		if c.form == nil {
			return false
		}
		if _, known := c.form.Kind(m.Name.Text); !known {
			return false // zwykła właściwość, np. pętla po wierszach [Lines]
		}
	}
	c.control(ref.Name)
	return true
}

// property sprawdza słowo po kropce za kontrolką: słowo języka, atrybut tego rodzaju kontrolki albo, przy
// polu wyboru, kolumna wskazanego rekordu.
func (c *fileCheck) property(m *syntax.MemberExpr, assigned bool) {
	ref, ok := m.X.(*syntax.FormRef)
	if !ok {
		c.expr(m.X)
		return
	}
	ctl := c.control(ref.Name)
	if ctl == nil || m.Name.Quoted || m.Origin != "" {
		return
	}
	k, _ := c.form.Kind(ctl.Kind)
	word := strings.ToLower(m.Name.Text)
	switch {
	case word == "count" && !k.Rows, word == "value" && !k.Value:
		c.report(m.Name.Pos, ErrUnknownProperty, "[%s] (%s) has no %s", ctl.Name, ctl.Kind, m.Name.Text)
	case languageWords[word]:
	case form.Has(k.Attributes, word):
		if assigned && !form.Has(ctl.Variable, word) {
			c.report(m.Name.Pos, ErrNotVariable,
				"[%s].%s cannot change while the form is open; name it in the form file: var=\"%s\"", ctl.Name, word, word)
		}
	case k.Rows:
		// kolumna rekordu, na który wskazuje pole wyboru; sprawdzi ją etap typów
	default:
		c.report(m.Name.Pos, ErrUnknownProperty, "[%s] (%s) has no %s", ctl.Name, ctl.Kind, m.Name.Text)
	}
}

// idleButtons ostrzega o kontrolce do klikania, która nic nie robi: bez type, bez result i bez obsługi click,
// także zbiorczej (ADR 0001 pkt 121).
func (c *fileCheck) idleButtons() {
	d := c.f.form()
	if c.form == nil || d == nil {
		return
	}
	inside := func(ctl *form.Control, box string) bool {
		if strings.EqualFold(box, c.form.Name) {
			return true
		}
		for at, n := ctl.Parent, 0; at != "" && n < 1000; n++ {
			if strings.EqualFold(at, box) {
				return true
			}
			parent := c.form.Control(at)
			if parent == nil {
				break
			}
			at = parent.Parent
		}
		return false
	}
	for i := range c.form.Controls {
		ctl := &c.form.Controls[i]
		if k, _ := c.form.Kind(ctl.Kind); !k.Clickable || ctl.Set["type"] != "" || ctl.Set["result"] != "" {
			continue
		}
		handled := false
		for _, decl := range c.f.tree.Decls {
			h, ok := decl.(*syntax.HandlerDecl)
			if !ok || h.When != "on" || h.In == nil || !strings.EqualFold(h.Event.Text, "click") {
				continue
			}
			switch {
			case h.In.All:
				handled = handled || inside(ctl, h.In.Name.Text)
			case h.In.Kind != nil:
				handled = handled || strings.EqualFold(h.In.Kind.Text, ctl.Kind) && inside(ctl, h.In.Name.Text)
			default:
				handled = handled || strings.EqualFold(h.In.Name.Text, ctl.Name)
			}
		}
		if !handled {
			c.p.warn(c.f.name, d.Name.Pos, WarnIdleButton, "[%s] does nothing: the form gives it no type and no result, and the script has no on click in [%s]", ctl.Name, ctl.Name)
		}
	}
}
