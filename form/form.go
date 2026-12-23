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
	// Filled says that the form file itself holds the values that fill the form (in sform: its <data> element).
	Filled bool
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
	Value  bool     // the element holds a value
	Rows   bool     // the element shows rows: a grid, a lookup, a tree
	Window bool     // the element is the form itself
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
