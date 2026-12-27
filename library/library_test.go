package library

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/godecimalgo/decimal"
)

func one(name string, params []string, fn any) Library {
	return Library{Name: "lib", Version: "v1.0.0", Functions: []Function{{Name: name, Params: params, Func: fn}}}
}

// REQ: LIB-001
func TestSignatures(t *testing.T) {
	for want, l := range map[string]Library{
		"f(a: text): file":      one("f", []string{"a"}, func(string) (File, error) { return File{}, nil }),
		"f(a: int, b: decimal)": one("f", []string{"a", "b"}, func(int64, decimal.Decimal) error { return nil }),
		"f(a: date): datetime":  one("f", []string{"a"}, func(Date) time.Time { return time.Time{} }),
		"f(a: bool, b: file)":   one("f", []string{"a", "b"}, func(*bool, *File) {}),
		"f(): decimal":          one("f", nil, func() *decimal.Decimal { return nil }),
	} {
		s, err := NewSet(l)
		if err != nil {
			t.Fatal(want, err)
		}
		if got := s.Library("LIB").Function("F").String(); got != want {
			t.Errorf("%s, want %s", got, want)
		}
	}
	var none *Set
	if none.Library("lib") != nil || none.Libraries() != nil {
		t.Error("a nil set holds libraries")
	}
}

// REQ: LIB-001
func TestWrongLibraries(t *testing.T) {
	good := one("f", nil, func() {})
	rename := func(name, version string) Library { l := good; l.Name, l.Version = name, version; return l }
	twice := good
	twice.Functions = append(append([]Function(nil), good.Functions...), Function{Name: "F", Func: func() {}})
	for name, libs := range map[string][]Library{
		"upper case":        {rename("Lib", "v1")},
		"keyword":           {rename("open", "v1")},
		"user":              {rename("user", "v1")},
		"no version":        {rename("lib", "")},
		"version of two":    {rename("lib", "v1 v2")},
		"library twice":     {good, good},
		"function twice":    {twice},
		"function name":     {one("delete", nil, func() {})},
		"not a function":    {one("f", nil, 1)},
		"nil function":      {one("f", nil, (func())(nil))},
		"no function":       {one("f", nil, nil)},
		"unnamed parameter": {one("f", nil, func(string) {})},
		"parameter name":    {one("f", []string{"a b"}, func(string) {})},
		"variadic":          {one("f", []string{"a"}, func(...string) {})},
		"parameter type":    {one("f", []string{"a"}, func(int) {})},
		"result type":       {one("f", nil, func() []byte { return nil })},
		"two results":       {one("f", nil, func() (string, string) { return "", "" })},
	} {
		if _, err := NewSet(libs...); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// REQ: LIB-002
func TestCall(t *testing.T) {
	call := func(params []string, fn any, args ...any) (any, error) {
		t.Helper()
		s, err := NewSet(one("f", params, fn))
		if err != nil {
			t.Fatal(err)
		}
		return s.Library("lib").Function("f").Call(args)
	}
	a := []string{"a"}
	noon := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	if v, err := call(a, func(d Date) Date { return Date{d.AddDate(0, 0, 1)} }, noon); err != nil || !v.(time.Time).Equal(time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)) {
		t.Error("a date is a day without its time:", v, err)
	}
	if v, err := call(a, func(s *string) bool { return s == nil }, nil); err != nil || v != true {
		t.Error("null in an optional parameter:", v, err)
	}
	if v, err := call(a, func(s *string) *string { return s }, "x"); err != nil || v != "x" {
		t.Error("a value in an optional parameter:", v, err)
	}
	if v, err := call(a, func(s *string) *string { return s }, nil); err != nil || v != nil {
		t.Error("an empty result:", v, err)
	}
	if v, err := call(nil, func() File { return File{} }); err != nil || v != nil {
		t.Error("an empty file:", v, err)
	}
	if v, err := call(nil, func() error { return nil }); err != nil || v != nil {
		t.Error("a function without a value:", v, err)
	}
	refusal := &Refusal{Code: "lib.bad", Text: "no"}
	var got *Refusal
	if _, err := call(nil, func() (string, error) { return "x", refusal }); !errors.As(err, &got) || got.Error() != "lib.bad: no" {
		t.Error("a refusal:", err)
	}
	for name, err := range map[string]error{
		"empty":     second(call(a, func(string) {}, nil)),
		"wrong":     second(call(a, func(string) {}, int64(1))),
		"too few":   second(call(a, func(string) {})),
		"panicking": second(call(nil, func() { panic("boom") })),
	} {
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	f := File{Name: "a.txt", Data: []byte("x")}
	if !f.Equal(File{Name: "a.txt", Data: []byte("x")}) || f.Equal(File{Name: "a.txt"}) || f.Equal(File{Name: "b.txt", Data: f.Data}) {
		t.Error("Equal compares the name and the content")
	}
}

func second(_ any, err error) error { return err }

func TestModuleVersion(t *testing.T) {
	if v := ModuleVersion("example.com/none"); v != "devel" {
		t.Error(v)
	}
	if v := ModuleVersion("github.com/polestorm/goslogicgo"); v == "" || strings.Contains(v, " ") {
		t.Errorf("%q", v)
	}
}
