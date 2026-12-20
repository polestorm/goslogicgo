//go:build sform

// Package sformbind reads sform files (*.sform.xml) with gosformgo and gives the compiler their model.
//
// Until gosformgo has a released, signed tag the package is built only with the build tag "sform" and a Go
// workspace that holds both modules (docs/testing.md); the module does not require gosformgo yet.
package sformbind

import (
	"bytes"
	"strings"

	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/goslogicgo/form"
)

// Read is a form.Reader for sform files.
func Read(name string, src []byte) (*form.Form, error) {
	parsed, err := sform.Parse(bytes.NewReader(src))
	if err != nil {
		return nil, err
	}
	c := parsed.Contract
	variable := map[string][]string{}
	for _, v := range c.Variables {
		variable[v.Name] = v.Attributes
	}
	rows := map[string][]sform.Field{}
	for _, g := range c.Grids {
		rows[g.Name] = g.Columns
	}
	f := &form.Form{Name: c.FormName, Kinds: kinds()}
	for _, field := range c.Fields {
		ctl := form.Control{Name: field.Name, Kind: field.Element, Parent: field.Parent, Variable: variable[field.Name]}
		for _, col := range rows[field.Name] {
			ctl.Columns = append(ctl.Columns, form.Control{Name: col.Name, Kind: col.Element})
		}
		f.Controls = append(f.Controls, ctl)
	}
	return f, nil
}

func kinds() map[string]form.Kind {
	out := map[string]form.Kind{}
	for _, e := range sform.Vocabulary() {
		k := form.Kind{Value: e.Control, Rows: e.RowScope, Window: e.Root}
		k.Types = map[string]string{}
		for _, a := range e.Attributes {
			k.Attributes = append(k.Attributes, a.Name)
			if t := attributeTypes[a.Type]; t != "" {
				k.Types[strings.ToLower(a.Name)] = t
			}
		}
		for _, ev := range e.Events {
			k.Events = append(k.Events, ev.Name)
		}
		out[strings.ToLower(e.Name)] = k
	}
	return out
}

// attributeTypes maps the types of sform attributes to the types of slogic.
var attributeTypes = map[string]string{
	"bool": "bool", "text": "text", "enum": "text", "integer": "int", "number": "decimal", "date": "date",
}
