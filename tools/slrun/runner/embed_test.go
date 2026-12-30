package runner

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/tools/slrun/program"
)

// An editor runs a program with libraries in a separate process: it reads the address and the log as lines of JSON and
// sees changes of the files, and the process ends with the end of the input.
//
// REQ: LIB-014
func TestEmbed(t *testing.T) {
	dir := t.TempDir()
	app := filepath.Join(dir, "app.slogic")
	script := filepath.Join(dir, "W.slogic")
	const code = "form [W];\n\non create {\n  log \"fits {label.fits(\"a\")}\";\n}\n"
	write(t, map[string]string{
		app:                               "library label;\nstart [W];\n",
		filepath.Join(dir, "W.sform.xml"): `<form name="W" caption="First"><edit name="Text"/></form>`,
		script:                            code,
	})
	set := labels(t, "v1.0.0")
	in, stop := io.Pipe()
	out, w := io.Pipe()
	ended := make(chan int, 1)
	go func() { ended <- embed([]string{"-base", "/run/", "-debug", dir}, set, in, w, os.Stderr); w.Close() }()
	rows := make(chan map[string]any, 100)
	go func() {
		defer close(rows)
		for s := bufio.NewScanner(out); s.Scan(); {
			row := map[string]any{}
			if err := json.Unmarshal(s.Bytes(), &row); err != nil {
				t.Errorf("%s: %v", s.Text(), err)
			}
			rows <- row
		}
	}()
	// next waits for a line that meets the condition
	next := func(what string, ok func(map[string]any) bool) map[string]any {
		t.Helper()
		limit := time.After(10 * time.Second)
		for {
			select {
			case row, open := <-rows:
				if !open {
					t.Fatalf("the output ended before %s", what)
				}
				if ok(row) {
					return row
				}
			case <-limit:
				t.Fatalf("no %s", what)
			}
		}
	}
	first := next("first line", func(map[string]any) bool { return true })
	url, _ := first["url"].(string)
	if first["type"] != "ready" || first["format"] != 1.0 || !strings.HasPrefix(url, "http://127.0.0.1:") || !strings.HasSuffix(url, "/run/") {
		t.Fatalf("%v", first)
	}
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 10 * time.Second}
	get := func() (int, string) {
		t.Helper()
		resp, err := client.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(body)
	}
	if status, body := get(); status != 200 || !strings.Contains(body, "First") {
		t.Fatalf("%d %s", status, body)
	}
	logged := next("log entry", func(row map[string]any) bool { return row["type"] == "trace" && row["kind"] == "log" })
	if !strings.HasPrefix(logged["text"].(string), "log fits ") || logged["file"] != "W.slogic" || logged["line"] != 4.0 {
		t.Errorf("%v", logged)
	}
	if _, err := time.Parse(time.RFC3339, logged["time"].(string)); err != nil {
		t.Error(err)
	}
	event := next("event", func(row map[string]any) bool { return row["type"] == "trace" && row["blocks"] != nil })
	if block := event["blocks"].([]any)[0].(map[string]any); block["file"] != "W.slogic" || block["line"] != 3.0 {
		t.Errorf("%v", event)
	}

	// a change with an error leaves the old program and reports the error, a good one is visible at once
	write(t, map[string]string{script: code + "\nrules { [Text].enabled = label.none(1); }\n"})
	next("problem", func(row map[string]any) bool {
		return row["type"] == "log" && strings.Contains(row["text"].(string), "name.unknown-function")
	})
	write(t, map[string]string{script: code, filepath.Join(dir, "W.sform.xml"): `<form name="W" caption="Second one"><edit name="Text"/></form>`})
	if status, body := get(); status != 200 || !strings.Contains(body, "Second one") {
		t.Errorf("after a change: %d %s", status, body)
	}

	stop.Close()
	go func() {
		for range rows {
		}
	}()
	select {
	case code := <-ended:
		if code != 0 {
			t.Errorf("code %d", code)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the end of the input does not end the program")
	}
	if _, err := client.Get(url); err == nil {
		t.Error("the address still answers")
	}
}

// A program that does not start gives one line with the reason; the editor removes a difference of the database itself,
// having only the description of the libraries.
//
// REQ: LIB-014
func TestEmbedDoesNotStart(t *testing.T) {
	dir := t.TempDir()
	form := `<form name="W"><edit name="Text"/></form>`
	write(t, map[string]string{
		filepath.Join(dir, "app.slogic"):  "library label;\ndatabase \"d.db\" schema \"schema.sql\";\nstart [W];\n",
		filepath.Join(dir, "W.sform.xml"): form,
		filepath.Join(dir, "W.slogic"):    "form [W];\n",
		filepath.Join(dir, "schema.sql"):  "schema for sqlite;\n\ncreate table T (Id int primary key auto);\n",
	})
	start := func(set *library.Set) (int, embedStart) {
		t.Helper()
		var out bytes.Buffer
		code := embed([]string{dir}, set, strings.NewReader(""), &out, os.Stderr)
		var first embedStart
		line, _, _ := strings.Cut(out.String(), "\n")
		if err := json.Unmarshal([]byte(line), &first); err != nil {
			t.Fatalf("%v: %s", err, &out)
		}
		return code, first
	}
	if code, first := start(nil); code != 1 || first.Type != "error" || first.Schema != nil || len(first.Problems) != 1 || !strings.Contains(first.Problems[0], "program.library") {
		t.Errorf("without the library: %d %+v", code, first)
	}
	set := labels(t, "v1.0.0")
	if code, first := start(set); code != 0 || first.Type != "ready" {
		t.Fatalf("%d %+v", code, first)
	}
	write(t, map[string]string{filepath.Join(dir, "schema.sql"): "schema for sqlite;\n\ncreate table T (Id int primary key auto, Name text);\n"})
	if code, first := start(set); code != 1 || first.Schema == nil || first.Schema.Steps != 1 || first.Schema.Database != "d.db" {
		t.Fatalf("a different database: %d %+v", code, first)
	}
	described, err := library.FromDescription(set.Describe())
	if err != nil {
		t.Fatal(err)
	}
	p := &program.Program{Dir: dir, Libraries: described}
	if made, left, err := p.Migrate(); err != nil || made != 1 || len(left.Steps) != 0 {
		t.Errorf("migrate with the description: %d %v", made, err)
	}
	if code, first := start(set); code != 0 || first.Type != "ready" {
		t.Errorf("after the migration: %d %+v", code, first)
	}
}
