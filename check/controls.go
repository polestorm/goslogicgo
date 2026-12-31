package check

import (
	"io/fs"
	"sort"
	"strings"

	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/syntax"
)

// languageWords are the words of the language after a dot (ADR 0001 point 131); a data name that reads the same is
// written in quotes.
var languageWords = map[string]bool{"isset": true, "isempty": true, "old": true, "changed": true, "value": true, "count": true}

// loadForms reads the form files of the program when the caller gave a reader.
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
		src, err := fs.ReadFile(p.dir, file)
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

// control finds a control of the window. It returns nil also when we do not read forms or when the name means the
// window itself; it reports a missing control.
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

// grid checks that the name means a control with rows (a grid).
func (c *fileCheck) grid(name syntax.Name) {
	ctl := c.control(name)
	if ctl == nil {
		return
	}
	if k, _ := c.form.Kind(ctl.Kind); !k.Rows {
		c.report(name.Pos, ErrNotAGrid, "[%s] (%s) has no rows; rows belong to a grid", ctl.Name, ctl.Kind)
	}
}

// handler checks what an on, before or after block is attached to.
func (c *fileCheck) handler(d *syntax.HandlerDecl) {
	if c.p.forms == nil {
		return
	}
	if d.When != "on" {
		// actions on data: without "in" they concern the record of the window, with "in" the rows of a grid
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
		} else if d.Arg != nil && k.Rows && !k.Value && len(k.RowEvents) > 0 && !form.Has(k.RowEvents, d.Event.Text) {
			c.report(d.Arg.Pos, ErrNoRow, "%s in [%s] concerns the whole %s and brings no row, so $%s would be empty; events with a row: %s",
				d.Event.Text, ctl.Name, ctl.Kind, d.Arg.Text, strings.Join(k.RowEvents, ", "))
		}
	}
}

// kind checks the kind of control in the notation [Container].kind.
func (c *fileCheck) kind(name syntax.Name) (form.Kind, bool) {
	k, ok := c.form.Kind(name.Text)
	if !ok {
		c.report(name.Pos, ErrUnknownKind, "the form has no kind of control %q", name.Text)
	}
	return k, ok
}

// controlsOf recognises the source of a loop over controls: [Container].kind or [Container].* (point 107).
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
			return false // an ordinary property, for example a loop over the rows of [Lines]
		}
	}
	c.control(ref.Name)
	return true
}

// property checks the word after the dot behind a control: a word of the language, an attribute of this kind of control
// or, for a lookup field, a column of the record it points to.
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
	case word == "count" && !k.Rows, (word == "value" || word == "isset" || word == "isempty") && !k.Value:
		c.report(m.Name.Pos, ErrUnknownProperty, "[%s] (%s) has no %s", ctl.Name, ctl.Kind, m.Name.Text)
	case languageWords[word]:
	case form.Has(k.Attributes, word):
		if assigned && !form.Has(ctl.Variable, word) {
			c.report(m.Name.Pos, ErrNotVariable,
				"[%s].%s cannot change while the form is open; name it in the form file: var=\"%s\"", ctl.Name, word, word)
		}
	case k.Rows && k.Value:
		// a column of the record the lookup field points to; the type stage will check it
	default:
		c.report(m.Name.Pos, ErrUnknownProperty, "[%s] (%s) has no %s", ctl.Name, ctl.Kind, m.Name.Text)
	}
}

// idleButtons warns about a control to be clicked that does nothing: without type, without result and without a click
// handler, also a group one (ADR 0001 point 121).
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
