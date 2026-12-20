//go:build sform

package sformbind

import (
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/polestorm/gosformgo/sform"
)

// Debug turns on the debugging log of a development run: every window with a <debug> element in its form
// shows one line for each event the machine handles, and the start window begins with what the program is
// made of. The binding reads no clock itself: the tool gives it.
type Debug struct {
	// Now gives the time printed at the start of a line.
	Now func() time.Time
	// Dir names the directory of the program as the tool was given it; it is only printed.
	Dir string
}

// stamp: godzina wiersza dziennika, z milisekundami.
func (d *Debug) stamp() string {
	if d.Now == nil {
		return ""
	}
	return d.Now().Format("15:04:05.000") + " "
}

// event zapisuje jedno zdarzenie w jednym wierszu: godzina, [Element], zdarzenie, argumenty i wynik, gdy
// zdarzenie skończyło się odmową albo błędem.
func (d *Debug) event(w *sform.Window, element, event string, args sform.Args, err error) {
	var b strings.Builder
	b.WriteString(d.stamp())
	b.WriteString("[" + element + "] " + event)
	keys := make([]string, 0, len(args))
	for k, v := range args {
		if v != nil && v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.WriteString(" " + k + "=" + debugValue(args[k]))
	}
	// zmiana pola nie niesie argumentów: pokazujemy wartość, którą pole ma po zmianie
	if _, row := args["row"]; event == "change" && !row {
		if v, getErr := w.Get(element, "value"); getErr == nil {
			b.WriteString(" value=" + debugValue(v))
		}
	}
	if err != nil {
		b.WriteString(" -> " + oneLine(err.Error()))
	}
	w.Debug(b.String())
}

// debugValue zapisuje argument zdarzenia w jednym wierszu; wartości wiersza siatki w porządku nazw kolumn.
func debugValue(v any) string {
	switch v := v.(type) {
	case map[string]any:
		names := make([]string, 0, len(v))
		for name := range v {
			names = append(names, name)
		}
		sort.Strings(names)
		parts := make([]string, len(names))
		for i, name := range names {
			parts[i] = name + ":" + debugValue(v[name])
		}
		return "{" + strings.Join(parts, " ") + "}"
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = debugValue(item)
		}
		return "[" + strings.Join(parts, " ") + "]"
	case sform.Decimal:
		return v.String()
	case *sform.Decimal:
		if v == nil {
			return "null"
		}
		return v.String()
	case sform.Row:
		return "#" + v.Key
	case *sform.Row:
		if v == nil {
			return "null"
		}
		return "#" + v.Key
	case string:
		return fmt.Sprintf("%q", v)
	case time.Time:
		if v.Hour() == 0 && v.Minute() == 0 && v.Second() == 0 {
			return v.Format("2006-01-02")
		}
		return v.Format("2006-01-02 15:04:05")
	case nil:
		return "null"
	}
	return oneLine(fmt.Sprint(v))
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// intro: pierwsze wiersze dziennika okna startowego: z czego składa się program.
func (d *Debug) intro(w *sform.Window, dir fs.FS, start string, windows int, database string) {
	var lines []string
	lines = append(lines, d.stamp()+"slogic: program "+d.Dir)
	entries, _ := fs.ReadDir(dir, ".")
	var total int64
	count := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !(strings.HasSuffix(name, ".slogic") || strings.HasSuffix(name, ".sform.xml") || strings.HasSuffix(name, ".sql")) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		count++
		total += info.Size()
		lines = append(lines, fmt.Sprintf("  %-32s %7d B  %s", name, info.Size(), info.ModTime().Format("2006-01-02 15:04:05")))
	}
	head := fmt.Sprintf("  files: %d, %d B; windows: %d; start: [%s]", count, total, windows, start)
	if database != "" {
		head += "; database: " + database
	}
	lines = append(lines[:1], append([]string{head}, lines[1:]...)...)
	w.Debug(strings.Join(lines, "\n"))
}
