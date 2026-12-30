package library

import (
	"encoding/json"
	"errors"
	"fmt"
)

// DescriptionFormat is the number of the format Describe writes. It changes when an older reader would
// misunderstand a description.
const DescriptionFormat = 1

type description struct {
	Format    int                  `json:"format"`
	Libraries []libraryDescription `json:"libraries"`
}

type libraryDescription struct {
	Name      string                `json:"name"`
	Version   string                `json:"version"`
	Doc       string                `json:"doc,omitempty"`
	Functions []functionDescription `json:"functions"`
}

type functionDescription struct {
	Name   string             `json:"name"`
	Doc    string             `json:"doc,omitempty"`
	Params []paramDescription `json:"params"`
	Result string             `json:"result,omitempty"`
}

type paramDescription struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Optional bool   `json:"optional,omitempty"`
}

// Describe writes the libraries of the set, with the signatures of their functions, as JSON: for an editor that was
// not built with them. FromDescription reads it back.
func (s *Set) Describe() []byte {
	d := description{Format: DescriptionFormat, Libraries: []libraryDescription{}}
	for _, e := range s.Libraries() {
		l := libraryDescription{Name: e.Name, Version: e.Version, Doc: e.Doc, Functions: []functionDescription{}}
		for _, f := range e.functions {
			fd := functionDescription{Name: f.Name, Doc: f.Doc, Result: f.Result, Params: []paramDescription{}}
			for _, p := range f.Params {
				fd.Params = append(fd.Params, paramDescription(p))
			}
			l.Functions = append(l.Functions, fd)
		}
		d.Libraries = append(d.Libraries, l)
	}
	out, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		panic(err) // only texts and numbers
	}
	return append(out, '\n')
}

// ErrNotLinked is the error of Call for a function that is known from a description only.
var ErrNotLinked = errors.New("this tool knows the function from a description only; the slrun of the application can call it")

// FromDescription makes a Set for checking programs out of what Describe wrote. Its functions have their signatures and
// cannot be called: Call returns ErrNotLinked. The description is checked like the libraries given to NewSet.
func FromDescription(src []byte) (*Set, error) {
	var d description
	if err := json.Unmarshal(src, &d); err != nil {
		return nil, fmt.Errorf("description of libraries: %w", err)
	}
	if d.Format != DescriptionFormat {
		return nil, fmt.Errorf("description of libraries: format %d, and this tool reads %d", d.Format, DescriptionFormat)
	}
	known := map[string]bool{}
	for _, name := range types {
		known[name] = true
	}
	s := &Set{}
	for _, l := range d.Libraries {
		e, err := s.add(l.Name, l.Version, l.Doc)
		if err != nil {
			return nil, err
		}
		for _, f := range l.Functions {
			sig := &Signature{Library: l.Name, Name: f.Name, Doc: f.Doc, Result: f.Result}
			if !functionName.MatchString(f.Name) || keyword(f.Name) || f.Result != "" && !known[f.Result] {
				return nil, fmt.Errorf("%s.%s: not a function slogic can call", l.Name, f.Name)
			}
			for _, p := range f.Params {
				if !functionName.MatchString(p.Name) || !known[p.Type] {
					return nil, fmt.Errorf("%s.%s: parameter %q of the type %q", l.Name, f.Name, p.Name, p.Type)
				}
				sig.Params = append(sig.Params, Param(p))
			}
			if err := e.add(sig); err != nil {
				return nil, err
			}
		}
	}
	s.sort()
	return s, nil
}
