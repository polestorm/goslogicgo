// Package library lets a program written in Go give functions to slogic scripts (ADR 0001, decision 176).
//
// A library is a name, a version and a list of ordinary Go functions. The types of a function in slogic follow
// from its Go signature, so the two cannot disagree:
//
//	Go                slogic
//	string            text
//	int64             int
//	decimal.Decimal   decimal
//	bool              bool
//	Date              date
//	time.Time         datetime
//	File              file
//
// A pointer to one of these types may be empty: as a parameter it takes null, as a result it may give null. A
// parameter that is not a pointer is never empty: the machine stops the event before the call. A function
// returns nothing, a value, an error, or a value and an error.
//
// A script names the library in app.slogic (library barcode;) and calls its functions like those of a shared
// file (barcode.qr([Number])). The program that runs scripts gets its libraries when it is built.
//
// A function gets its arguments and nothing else: not the database, the window or the person signed in.
// Several windows may call it at the same time. It must not change the content of a File it was given.
package library

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/polestorm/godecimalgo/decimal"
	"github.com/polestorm/goslogicgo/syntax"
)

// File is a document or a picture: the type file of slogic.
type File struct {
	Name string // with its extension, without a directory: "label.svg"
	Data []byte
}

// Empty reports whether there is no file: neither a name nor a content.
func (f File) Empty() bool { return f.Name == "" && len(f.Data) == 0 }

// Equal reports whether both files have the same name and the same content.
func (f File) Equal(g File) bool { return f.Name == g.Name && bytes.Equal(f.Data, g.Data) }

// Date is a day without the time of day: the type date of slogic.
type Date struct{ time.Time }

// Library is a set of functions under one name.
type Library struct {
	// Name is how scripts call the library: lower-case letters and digits, starting with a letter.
	Name string
	// Version says which version of the functions this is. A package of a program records it, and a program
	// starts only with the version it was packed with, so it must change whenever a function may give another
	// result. ModuleVersion reads it from the go.mod of the built program.
	Version string
	// Doc is one or two sentences for an editor.
	Doc       string
	Functions []Function
}

// Function is one function of a library.
type Function struct {
	Name string // letters and digits, starting with a letter; found without regard to the case of letters
	Doc  string // one or two sentences for an editor
	// Params names the parameters of Func, in their order.
	Params []string
	// Func is the Go function; its signature gives the types (see the package comment).
	Func any
}

// Refusal is the error of a function that got data the user can correct, such as a number with a character a
// barcode cannot hold. The event stops as after fail: the user sees the text and the window stays open. Any
// other error is a failure of the program: it stops the event too, and goes to the log with its place in the
// script.
type Refusal struct {
	Code  string            // stable, with the name of the library: "barcode.character"
	Text  string            // the message in English
	Texts map[string]string // the message in other languages, by the code of the language: "pl"
}

func (r *Refusal) Error() string { return r.Code + ": " + r.Text }

// Param is a parameter of a function as slogic sees it.
type Param struct {
	Name     string
	Type     string // the name of a slogic type
	Optional bool   // takes null
}

// Signature is a function of a Set, ready to be checked and called.
type Signature struct {
	Library string // the name of the library
	Name    string
	Doc     string
	Params  []Param
	Result  string // the name of a slogic type; empty for a function that gives no value

	fn       reflect.Value
	hasError bool
}

// String returns the signature in the notation of slogic: qr(text: text): file.
func (s *Signature) String() string {
	var b strings.Builder
	b.WriteString(s.Name + "(")
	for i, p := range s.Params {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(p.Name + ": " + p.Type)
	}
	b.WriteString(")")
	if s.Result != "" {
		b.WriteString(": " + s.Result)
	}
	return b.String()
}

// Entry is one library of a Set.
type Entry struct {
	Name, Version, Doc string

	functions []*Signature
}

// Functions lists the functions in the order the library gives them.
func (e *Entry) Functions() []*Signature { return append([]*Signature(nil), e.functions...) }

// Function finds a function, whatever the case of the letters, or returns nil.
func (e *Entry) Function(name string) *Signature {
	for _, f := range e.functions {
		if strings.EqualFold(f.Name, name) {
			return f
		}
	}
	return nil
}

// Set holds the libraries of one program. A nil Set holds none.
type Set struct{ entries []*Entry }

var (
	libraryName  = regexp.MustCompile(`^[a-z][a-z0-9]*$`)
	functionName = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]*$`)
	versionText  = regexp.MustCompile(`^\S+$`)
)

// NewSet checks the libraries and puts them together. An error is a mistake in the Go program: a name that a
// script could not write, a library or a function given twice, or a type slogic does not have.
func NewSet(libraries ...Library) (*Set, error) {
	s := &Set{}
	for _, l := range libraries {
		e, err := s.add(l.Name, l.Version, l.Doc)
		if err != nil {
			return nil, err
		}
		for _, f := range l.Functions {
			sig, err := signature(l.Name, f)
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", l.Name, f.Name, err)
			}
			if err := e.add(sig); err != nil {
				return nil, err
			}
		}
	}
	s.sort()
	return s, nil
}

// add adds an empty library after checking the name and the version.
func (s *Set) add(name, version, doc string) (*Entry, error) {
	switch {
	case !libraryName.MatchString(name) || name == "user" || name == syntax.SQLMeta || keyword(name): // user.id reads as the signed-in person, sqlmeta is built in
		return nil, fmt.Errorf("library %q: a name has lower-case letters and digits and is not a word of slogic", name)
	case s.Library(name) != nil:
		return nil, fmt.Errorf("library %s is given twice", name)
	case !versionText.MatchString(version):
		return nil, fmt.Errorf("library %s: a version is needed, without spaces, and this is %q", name, version)
	}
	e := &Entry{Name: name, Version: version, Doc: doc}
	s.entries = append(s.entries, e)
	return e, nil
}

func (e *Entry) add(sig *Signature) error {
	if e.Function(sig.Name) != nil {
		return fmt.Errorf("%s.%s is given twice", e.Name, sig.Name)
	}
	e.functions = append(e.functions, sig)
	return nil
}

func (s *Set) sort() {
	sort.Slice(s.entries, func(i, j int) bool { return s.entries[i].Name < s.entries[j].Name })
}

// Libraries lists the libraries in the order of their names.
func (s *Set) Libraries() []*Entry {
	if s == nil {
		return nil
	}
	return append([]*Entry(nil), s.entries...)
}

// Library finds a library, whatever the case of the letters, or returns nil.
func (s *Set) Library(name string) *Entry {
	if s == nil {
		return nil
	}
	for _, e := range s.entries {
		if strings.EqualFold(e.Name, name) {
			return e
		}
	}
	return nil
}

var types = map[reflect.Type]string{
	reflect.TypeFor[string]():          "text",
	reflect.TypeFor[int64]():           "int",
	reflect.TypeFor[decimal.Decimal](): "decimal",
	reflect.TypeFor[bool]():            "bool",
	reflect.TypeFor[Date]():            "date",
	reflect.TypeFor[time.Time]():       "datetime",
	reflect.TypeFor[File]():            "file",
}

var errorType = reflect.TypeFor[error]()

// typeOf: the name of the slogic type and whether the value can be empty.
func typeOf(t reflect.Type) (name string, optional, ok bool) {
	if t.Kind() == reflect.Pointer {
		t, optional = t.Elem(), true
	}
	name, ok = types[t]
	return name, optional, ok
}

func signature(library string, f Function) (*Signature, error) {
	if !functionName.MatchString(f.Name) || keyword(f.Name) {
		return nil, errors.New("a name has letters and digits and is not a word of slogic")
	}
	fn := reflect.ValueOf(f.Func)
	if !fn.IsValid() || fn.Kind() != reflect.Func || fn.IsNil() {
		return nil, errors.New("Func is not a function")
	}
	t := fn.Type()
	if t.IsVariadic() {
		return nil, errors.New("a function with a variable number of parameters is not supported")
	}
	if t.NumIn() != len(f.Params) {
		return nil, fmt.Errorf("the function has %d parameters and Params names %d", t.NumIn(), len(f.Params))
	}
	s := &Signature{Library: library, Name: f.Name, Doc: f.Doc, fn: fn}
	for i, name := range f.Params {
		typ, optional, ok := typeOf(t.In(i))
		if !ok {
			return nil, fmt.Errorf("parameter %s has the type %s, which slogic does not have", name, t.In(i))
		}
		if !functionName.MatchString(name) {
			return nil, fmt.Errorf("%q cannot name a parameter", name)
		}
		s.Params = append(s.Params, Param{Name: name, Type: typ, Optional: optional})
	}
	out := t.NumOut()
	if out > 0 && t.Out(out-1) == errorType {
		s.hasError = true
		out--
	}
	switch out {
	case 0:
	case 1:
		typ, _, ok := typeOf(t.Out(0))
		if !ok {
			return nil, fmt.Errorf("the result has the type %s, which slogic does not have", t.Out(0))
		}
		s.Result = typ
	default:
		return nil, errors.New("a function gives one value and an error at most")
	}
	return s, nil
}

func keyword(name string) bool {
	for _, word := range syntax.Keywords() {
		if strings.EqualFold(word, name) {
			return true
		}
	}
	return false
}

// Call runs the function. The arguments and the result are values of the machine: string, int64,
// decimal.Decimal, bool, time.Time and File, or nil for an empty one; there are as many arguments as Params,
// each of the type of its parameter, and nil only where the parameter is Optional. The machine and the check
// see to that; a wrong argument, and a panic of the function, come back as an error.
func (s *Signature) Call(args []any) (result any, err error) {
	defer func() {
		if p := recover(); p != nil {
			result, err = nil, fmt.Errorf("the function panicked: %v", p)
		}
	}()
	if len(args) != len(s.Params) {
		return nil, fmt.Errorf("called with %d values instead of %d", len(args), len(s.Params))
	}
	if !s.fn.IsValid() {
		return nil, ErrNotLinked
	}
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		if in[i], err = argument(a, s.fn.Type().In(i)); err != nil {
			return nil, fmt.Errorf("%s: %w", s.Params[i].Name, err)
		}
	}
	out := s.fn.Call(in)
	if s.hasError {
		if e, failed := out[len(out)-1].Interface().(error); failed && e != nil {
			return nil, e
		}
	}
	if s.Result == "" {
		return nil, nil
	}
	v := out[0]
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil, nil
		}
		v = v.Elem()
	}
	switch v := v.Interface().(type) {
	case Date:
		return time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.UTC), nil
	case File:
		if v.Empty() {
			return nil, nil
		}
		return v, nil
	default:
		return v, nil
	}
}

// argument turns a value of the machine into a parameter of a Go function.
func argument(v any, t reflect.Type) (reflect.Value, error) {
	optional := t.Kind() == reflect.Pointer
	if optional {
		t = t.Elem()
	}
	if v == nil {
		if !optional {
			return reflect.Value{}, errors.New("the value is empty")
		}
		return reflect.Zero(reflect.PointerTo(t)), nil
	}
	if d, ok := v.(time.Time); ok && t == reflect.TypeFor[Date]() {
		v = Date{d}
	}
	value := reflect.ValueOf(v)
	if value.Type() != t {
		return reflect.Value{}, fmt.Errorf("the value has the type %T instead of %s", v, types[t])
	}
	if !optional {
		return value, nil
	}
	p := reflect.New(t)
	p.Elem().Set(value)
	return p, nil
}

// ModuleVersion returns the version of a Go module in the running program, as its go.mod pins it, such as
// "v0.3.1". A module replaced by a local directory, and a program built without modules, give "devel".
func ModuleVersion(path string) string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "devel"
	}
	for _, m := range append([]*debug.Module{&info.Main}, info.Deps...) {
		if m.Path != path {
			continue
		}
		if m.Replace != nil {
			m = m.Replace
		}
		if m.Version == "" || m.Version == "(devel)" {
			return "devel"
		}
		return m.Version
	}
	return "devel"
}
