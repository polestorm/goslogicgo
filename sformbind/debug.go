//go:build sform

package sformbind

import (
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/polestorm/gosformgo/sform"

	"github.com/polestorm/goslogicgo/run"
)

// Debug turns on the debugging log of a development run: every window with a <debug> element in its form
// shows one line for each event the machine handles, and the start window begins with what the program is
// made of. The binding reads no clock itself: the tool gives it.
type Debug struct {
	// Now gives the time printed at the start of a line.
	Now func() time.Time
	// Dir names the directory of the program as the tool was given it; it is only printed.
	Dir string
	// Sink, when set, receives every entry of the log as data: of every window, whether its form has a
	// <debug> element or not. It is called in the goroutine that handles the event, so events of several
	// windows and browsers may call it at the same time.
	Sink func(DebugEvent)
	// Quiet keeps the log out of the windows: the entries go to Sink only.
	Quiet bool
}

// The kinds of a DebugEvent.
const (
	DebugIntro  = "intro" // what the program is made of; once for every start window
	DebugHandle = "event" // one event the machine handled
	DebugLog    = "log"   // a log statement of the script; File and Line name it
)

// DebugEvent is one entry of the debugging log, as a tool reads it.
type DebugEvent struct {
	Kind    string    // DebugIntro or DebugHandle
	Time    time.Time // zero when Debug has no clock
	Window  string    // the name of the window, as its form writes it
	Element string    // the control or the form the event belongs to
	Event   string
	// Text is the entry as the log of a window shows it, without the time; the intro has several lines.
	Text string
	// File and Line name the log statement of a DebugLog entry.
	File string
	Line int
	// Blocks lists the blocks of the script the event ran, in the order they started, each with its file and
	// line. An event no block handled has none.
	Blocks []run.Block
	// Error is what the event ended with, or empty. Refused tells a message for the user (fail, a conflict)
	// from an error of the program. ErrorFile and ErrorLine name the statement, when it is known.
	Error     string
	Refused   bool
	ErrorFile string
	ErrorLine int
}

// log writes the entry of a log statement: the text after the word "log", and the place in the script only for the receiver.
func (d *Debug) log(w *sform.Window, window, file string, line int, text string) {
	d.emit(w, DebugEvent{Kind: DebugLog, Window: window, Text: "log " + text, File: file, Line: line})
}

// now: the moment of the event for the receiver.
func (d *Debug) now() time.Time {
	if d.Now == nil {
		return time.Time{}
	}
	return d.Now()
}

// emit writes an entry in the log of the window and gives it to the receiver.
func (d *Debug) emit(w *sform.Window, ev DebugEvent) {
	ev.Time = d.now()
	if !d.Quiet {
		stamp := ""
		if d.Now != nil {
			stamp = ev.Time.Format("15:04:05.000") + " "
		}
		w.Debug(stamp + ev.Text)
	}
	if d.Sink != nil {
		d.Sink(ev)
	}
}

// event writes one event in one line: the time, [Element], the event, the arguments and the result, when the event ended
// with a refusal or an error.
func (d *Debug) event(w *sform.Window, window, element, event string, args sform.Args, blocks []run.Block, err error) {
	var b strings.Builder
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
	// a change of a field carries no arguments: we show the value the field has after the change
	if _, row := args["row"]; event == "change" && !row {
		if v, getErr := w.Get(element, "value"); getErr == nil {
			b.WriteString(" value=" + debugValue(v))
		}
	}
	ev := DebugEvent{Kind: DebugHandle, Window: window, Element: element, Event: event, Blocks: blocks}
	if err != nil {
		b.WriteString(" -> " + oneLine(err.Error()))
		ev.Error = err.Error()
		var user *run.UserError
		var failed *run.Error
		switch {
		case errors.As(err, &user):
			ev.Refused, ev.ErrorFile, ev.ErrorLine = true, user.File, user.Line
		case errors.As(err, &failed):
			ev.ErrorFile, ev.ErrorLine = failed.File, failed.Pos.Line
		}
	}
	ev.Text = b.String()
	d.emit(w, ev)
}

// debugValue writes an argument of an event in one line; the values of a grid row in the order of the names of the columns.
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
	case sform.Attachment:
		return fmt.Sprintf("%q (%d B)", v.Name, len(v.Data)) // the content of a file does not go to the log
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

// intro: the first lines of the log of the start window: what the program consists of.
func (d *Debug) intro(w *sform.Window, dir fs.FS, start string, windows int, database string) {
	var lines []string
	lines = append(lines, "slogic: program "+d.Dir)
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
	d.emit(w, DebugEvent{Kind: DebugIntro, Window: start, Text: strings.Join(lines, "\n")})
}
