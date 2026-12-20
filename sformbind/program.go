//go:build sform

package sformbind

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/run"
)

// Program runs a slogic program as the program of sform forms: it passes every event to the machine and
// lets the machine read and change the window.
type Program struct {
	m    *run.Machine
	mu   sync.Mutex
	open map[*sform.Window]*run.Instance
}

// NewProgram wraps a machine for sform.
func NewProgram(m *run.Machine) *Program {
	return &Program{m: m, open: map[*sform.Window]*run.Instance{}}
}

// Listens lists the events the script handles, and "create" of the form, where the window gets its state.
func (p *Program) Listens(form string) []sform.Listen {
	out := []sform.Listen{{Element: form, Event: "create"}}
	for _, l := range p.m.Listens(form) {
		if strings.EqualFold(l.Element, form) && l.Event == "create" {
			continue
		}
		out = append(out, sform.Listen{Element: l.Element, Event: l.Event})
	}
	return out
}

// Handle runs one event in the machine. What fail says goes to the user as it is.
func (p *Program) Handle(w *sform.Window, element, event string, args sform.Args) error {
	p.mu.Lock()
	in := p.open[w]
	if in == nil {
		if event != "create" {
			p.mu.Unlock()
			return fmt.Errorf("run.window: an event of a window the program did not open: %s %s", element, event)
		}
		var err error
		if in, err = p.m.Open(element, &window{w: w, closed: func() { p.forget(w) }}); err != nil {
			p.mu.Unlock()
			return err
		}
		p.open[w] = in
	}
	p.mu.Unlock()
	err := in.Handle(element, event, args)
	var user *run.UserError
	if errors.As(err, &user) {
		return &sform.UserError{Text: user.Text}
	}
	return err
}

func (p *Program) forget(w *sform.Window) {
	p.mu.Lock()
	delete(p.open, w)
	p.mu.Unlock()
}

// window is a sform window as the machine sees it.
type window struct {
	w      *sform.Window
	closed func()
}

func (a *window) Get(control, property string) (any, error) {
	v, err := a.w.Get(control, property)
	if err != nil {
		return nil, err
	}
	switch v := v.(type) {
	case sform.Decimal:
		d, ok := run.ParseDecimal(v.String())
		if !ok {
			return nil, fmt.Errorf("the number %s of %s cannot be read", v, control)
		}
		return d, nil
	case *sform.Decimal:
		if v == nil {
			return nil, nil
		}
		d, _ := run.ParseDecimal(v.String())
		return d, nil
	}
	return v, nil
}

func (a *window) Set(control, property string, value any) error {
	v, err := toSform(value)
	if err != nil {
		return err
	}
	return a.w.Set(control, property, v)
}

func (a *window) Close(value any) error {
	defer a.closed()
	if value == nil {
		a.w.Close()
		return nil
	}
	v, err := toSform(value)
	if err != nil {
		return err
	}
	a.w.CloseWithValue(v)
	return nil
}

// toSform turns a value of the machine into a value sform takes.
func toSform(value any) (any, error) {
	if d, ok := value.(run.Decimal); ok {
		out, err := sform.ParseDecimal(d.String())
		if err != nil {
			return nil, fmt.Errorf("the number %s does not fit a field: %w", d, err)
		}
		return out, nil
	}
	return value, nil
}

// App builds the sform application of a loaded program: every window file with its form, all handled by the
// machine. The start window is added first, so "/" opens it.
func App(dir fs.FS, loaded *check.Loaded, m *run.Machine, lang string) (*sform.App, error) {
	var forms []*sform.Form
	for _, u := range loaded.Units {
		if u.Form == nil {
			continue
		}
		name := strings.TrimSuffix(u.File, u.File[len(u.File)-len(".slogic"):]) + ".sform.xml"
		src, err := fs.ReadFile(dir, name)
		if err != nil {
			return nil, err
		}
		f, err := sform.Parse(bytes.NewReader(src))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if strings.EqualFold(u.Name, loaded.Start) {
			forms = append([]*sform.Form{f}, forms...)
		} else {
			forms = append(forms, f)
		}
	}
	app := sform.NewApp(lang)
	if err := app.AddProgram(NewProgram(m), forms...); err != nil {
		return nil, err
	}
	return app, nil
}
