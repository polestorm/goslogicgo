package barcode

import (
	"bytes"
	"errors"
	pngimage "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/godecimalgo/decimal"
	"github.com/polestorm/goslogicgo/library"
)

// samples: for every kind a text it accepts, what the reader should read, the caption and a text it does not accept.
var samples = map[string]struct{ text, read, caption, bad string }{
	"qr":            {"Zażółć https://example.com/3", "Zażółć https://example.com/3", "", strings.Repeat("x", 3000)},
	"dataMatrix":    {"F-31/2026", "F-31/2026", "", strings.Repeat("x", 3000)},
	"pdf417":        {"Shipment 0039", "Shipment 0039", "", strings.Repeat("x", 3000)},
	"code128":       {"AB-12", "AB-12", "AB-12", "ż"},
	"ean13":         {"590123412345", "5901234123457", "5901234123457", "5901234123458"},
	"ean8":          {"9638507", "96385074", "96385074", "12"},
	"upca":          {"03600029145", "036000291452", "036000291452", "x"},
	"itf14":         {"1590123412345", "15901234123454", "15901234123454", ""},
	"gs1qr":         {"(01)09506000134352(10)AB-12", "", "", "09506000134352"},
	"gs1DataMatrix": {"(01)09506000134352(10)AB-12", "", "", "(01)09506000134353"},
	"gs1128":        {"(01)09506000134352(10)AB-12", "", "(01)09506000134352(10)AB-12", "(01)1"},
}

func call(t *testing.T, name string, args ...any) (any, error) {
	t.Helper()
	set, err := library.NewSet(Library)
	if err != nil {
		t.Fatal(err)
	}
	f := set.Library("barcode").Function(name)
	if f == nil {
		t.Fatalf("no function %s", name)
	}
	return f.Call(args)
}

// REQ: BAR-001, BAR-002, BAR-003
func TestKinds(t *testing.T) {
	if len(samples) != len(kinds) {
		t.Fatalf("%d samples for %d kinds", len(samples), len(kinds))
	}
	for _, k := range kinds {
		s := samples[k.name]
		v, err := call(t, k.name, s.text)
		if err != nil {
			t.Errorf("%s: %v", k.name, err)
			continue
		}
		file := v.(library.File)
		if file.Name != k.name+".svg" || !bytes.HasPrefix(file.Data, []byte("<svg")) {
			t.Errorf("%s: %s %.40s", k.name, file.Name, file.Data)
		}
		if v, err := call(t, "caption", strings.ToUpper(k.name), s.text); err != nil || s.caption == "" && v != nil || s.caption != "" && v != s.caption {
			t.Errorf("caption %s: %v %v", k.name, v, err)
		}
		if v, err := call(t, "fits", k.name, s.text); err != nil || v != true {
			t.Errorf("fits %s: %v %v", k.name, v, err)
		}
		if v, err := call(t, "fits", k.name, s.bad); err != nil || v != false {
			t.Errorf("fits %s with a wrong text: %v %v", k.name, v, err)
		}
		code := "barcode.text"
		if len(s.bad) > 1000 {
			code = "barcode.too-long"
		}
		_, err = call(t, k.name, s.bad)
		var refused *library.Refusal
		if !errors.As(err, &refused) || refused.Code != code || !strings.Contains(refused.Text, k.title) || !strings.Contains(refused.Texts["pl"], k.title) {
			t.Errorf("%s with a wrong text: %v", k.name, err)
		}
	}
	if v, err := call(t, "fits", "qr", nil); err != nil || v != false {
		t.Errorf("an empty text: %v %v", v, err)
	}
}

// The name of the kind and the size come from the author of the program: a wrong value is an error of the program, not a
// refusal of the data.
//
// REQ: BAR-004
func TestSizes(t *testing.T) {
	v, err := call(t, "svg", "ean8", "9638507", decimal.MustParse("0.5"))
	// 67 modules and a quiet zone of 7 on both sides
	if err != nil || !bytes.Contains(v.(library.File).Data, []byte(`width="40.5mm"`)) {
		t.Errorf("%v %v", v, err)
	}
	v, err = call(t, "png", "ean8", "9638507", int64(2))
	if err != nil || v.(library.File).Name != "ean8.png" {
		t.Fatal(v, err)
	}
	if img, err := pngimage.DecodeConfig(bytes.NewReader(v.(library.File).Data)); err != nil || img.Width != 162 {
		t.Errorf("%+v %v", img, err)
	}
	for _, c := range []struct {
		code, name string
		args       []any
	}{
		{"barcode.kind", "svg", []any{"aztec", "a", decimal.New(1, 0)}},
		{"barcode.kind", "png", []any{"", "a", int64(1)}},
		{"barcode.kind", "fits", []any{"aztec", nil}},
		{"barcode.kind", "caption", []any{"aztec", "a"}},
		{"barcode.size", "svg", []any{"qr", "a", decimal.MustParse("0.09")}},
		{"barcode.size", "svg", []any{"qr", "a", decimal.MustParse("10.1")}},
		{"barcode.size", "png", []any{"qr", "a", int64(0)}},
		{"barcode.size", "png", []any{"qr", "a", int64(MaxPixels + 1)}},
	} {
		_, err := call(t, c.name, c.args...)
		var refused *library.Refusal
		if err == nil || errors.As(err, &refused) || !strings.HasPrefix(err.Error(), c.code+": ") {
			t.Errorf("%s %v: %v", c.name, c.args, err)
		}
	}
}

// A reader made by others reads what was written: this guards that the name leads to the right code. Without zbar and dmtx
// (brew install zbar dmtx-utils) the test skips these codes; neither of them reads PDF417.
//
// REQ: BAR-005
func TestReadBack(t *testing.T) {
	read := 0
	for _, k := range kinds {
		tool := []string{"zbarimg", "-q", "--raw", "-S*.enable"}
		switch k.name {
		case "pdf417":
			continue
		case "dataMatrix", "gs1DataMatrix":
			tool = []string{"dmtxread", "-n"}
		}
		if _, err := exec.LookPath(tool[0]); err != nil {
			continue
		}
		s := samples[k.name]
		v, err := call(t, "png", k.name, s.text, int64(4))
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(t.TempDir(), "code.png")
		if err := os.WriteFile(file, v.(library.File).Data, 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(tool[0], append(tool[1:], file)...).Output()
		got := strings.Trim(string(out), "\r\n\x1d\xe8")
		want := s.read
		if k.element {
			want = "010950600013435210AB-12" // without brackets, as a scanner reads it
		}
		if err != nil || got != want {
			t.Errorf("%s: read %q, want %q (%v)", k.name, got, want, err)
		}
		read++
	}
	if read == 0 {
		t.Skip("neither zbarimg nor dmtxread is installed")
	}
	t.Logf("%d kinds read back", read)
}
