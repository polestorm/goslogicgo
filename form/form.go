// Package form holds what the compiler needs to know about a form file: the named controls of a window,
// their kinds, the attributes the program may change and the events each kind raises.
//
// The package does not read form files itself. A binding to a form library fills the model; the kernel of
// slogic (packages syntax, schema and check) does not import any form library.
package form

import "strings"

// Form is one window as its form file declares it.
type Form struct {
	Name     string
	Controls []Control       // the named controls and containers, in the order of the file
	Kinds    map[string]Kind // every kind of element the form library knows, by name
}

// Control is a named control or container of a form.
type Control struct {
	Name     string
	Kind     string    // the element of the form file: edit, number, grid, group, button, …
	Parent   string    // the nearest named container the control stands in; empty when only the form holds it
	Variable []string  // the attributes the program may change while the form is open
	Columns  []Control // the fields of one row, for a grid and for a lookup
	// Set holds the attributes the form file gives the control as literal values, by name in lower case:
	// readonly → "true", source → "Products". An attribute the program supplies is not here.
	Set map[string]string
}

// Kind describes one kind of element.
type Kind struct {
	Attributes []string // the attributes an element of this kind has
	// Types gives the slogic type of an attribute by its name in lower case: "bool", "text", "int", "decimal"
	// or "date"; an attribute that is missing here has a type the compiler does not check.
	Types  map[string]string
	Events []string // the events it raises
	// RowEvents lists those of the events that concern one row and bring it, such as select and open of a grid. The other
	// events of an element with rows, such as click and enter, concern the whole element.
	RowEvents []string
	Value     bool // the element holds a value
	Rows      bool // the element shows rows: a grid, a lookup, a tree
	Window    bool // the element is the form itself
	// Clickable is set for an element made to be clicked: a button, a menu item, a tool.
	Clickable bool
}

// Reader turns the contents of a form file into the model. The name is the file name, for messages.
type Reader func(name string, src []byte) (*Form, error)

// Control finds a control by name, whatever the case of the letters.
func (f *Form) Control(name string) *Control {
	for i := range f.Controls {
		if strings.EqualFold(f.Controls[i].Name, name) {
			return &f.Controls[i]
		}
	}
	return nil
}

// Kind finds a kind of element by name, whatever the case of the letters.
func (f *Form) Kind(name string) (Kind, bool) {
	k, ok := f.Kinds[strings.ToLower(name)]
	return k, ok
}

// Has reports whether the list holds the name, whatever the case of the letters.
func Has(list []string, name string) bool {
	for _, s := range list {
		if strings.EqualFold(s, name) {
			return true
		}
	}
	return false
}

// Event is an event the controls of a form raise, as an editor offers it after "on".
type Event struct {
	Name     string   // the event as the script writes it: click, change, open
	Kinds    []string // the kinds of element in this form that raise it, in the order of the file
	Controls []string // the named controls of these kinds, in the order of the file
	// Rows is set when every one of these controls brings a row with the event, so the block is written with "as $row".
	Rows bool
	// Insert is what an editor inserts, with "|" (syntax.Cursor) where the name of the control goes
	// and "‸" (syntax.Next) in the body.
	Insert string
}

// Events lists the events the named controls of the form raise, in the order of the first control that
// raises each. The events of the window itself are not here: they belong to the vocabulary of the language.
func (f *Form) Events() []Event {
	var out []Event
	at := map[string]int{}
	rows := map[string]bool{}
	for _, c := range f.Controls {
		k, ok := f.Kind(c.Kind)
		if !ok || k.Window {
			continue
		}
		for _, name := range k.Events {
			key := strings.ToLower(name)
			i, seen := at[key]
			if !seen {
				i = len(out)
				at[key], rows[key] = i, true
				out = append(out, Event{Name: name})
			}
			e := &out[i]
			if !Has(e.Kinds, c.Kind) {
				e.Kinds = append(e.Kinds, c.Kind)
			}
			e.Controls = append(e.Controls, c.Name)
			rows[key] = rows[key] && k.Rows && Has(k.RowEvents, name)
		}
	}
	for i := range out {
		e := &out[i]
		e.Rows = rows[strings.ToLower(e.Name)]
		e.Insert = "on " + e.Name + " in [|] {\n  ‸\n}"
		if e.Rows {
			e.Insert = "on " + e.Name + " in [|] as $row {\n  ‸\n}"
		}
	}
	return out
}
