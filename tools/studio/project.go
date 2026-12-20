package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

const (
	formSuffix   = ".sform.xml"
	scriptSuffix = ".slogic"
	appFile      = "app.slogic"
)

// unit to okno albo plik wspólny programu: formularz i skrypt o tej samej nazwie.
type unit struct {
	Name   string `json:"name"`
	Form   string `json:"form,omitempty"`   // nazwa pliku formularza, gdy jest
	Script string `json:"script,omitempty"` // nazwa pliku skryptu, gdy jest
}

// listing to pliki projektu tak, jak pokazuje je lewy panel: plik programu, okna, reszta.
type listing struct {
	App    bool     `json:"app"`
	Units  []unit   `json:"units"`
	Others []string `json:"others"`
}

// editable mówi, czy plik o tej nazwie wolno czytać i zapisywać z edytora: leży wprost w katalogu programu
// i jest skryptem, formularzem albo plikiem SQL.
func editable(name string) bool {
	if name == "" || name != filepath.Base(name) || strings.HasPrefix(name, ".") {
		return false
	}
	return language(name) != ""
}

func list(dir string) (listing, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return listing{}, err
	}
	out := listing{Units: []unit{}, Others: []string{}}
	byName := map[string]*unit{}
	var order []string
	at := func(name string) *unit {
		key := strings.ToLower(name)
		if byName[key] == nil {
			byName[key] = &unit{Name: name}
			order = append(order, key)
		}
		return byName[key]
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !editable(name) {
			continue
		}
		switch {
		case strings.EqualFold(name, appFile):
			out.App = true
		case strings.HasSuffix(name, formSuffix):
			at(strings.TrimSuffix(name, formSuffix)).Form = name
		case strings.HasSuffix(name, scriptSuffix):
			at(strings.TrimSuffix(name, scriptSuffix)).Script = name
		default:
			out.Others = append(out.Others, name)
		}
	}
	sort.Strings(order)
	for _, key := range order {
		out.Units = append(out.Units, *byName[key])
	}
	return out, nil
}

// errUnitName zgłasza nazwę, której nie da się użyć dla nowego okna; tekst jest dla autora programu.
var errUnitName = errors.New("nazwa okna zaczyna się literą i składa się z liter, cyfr i znaku _")

func validUnitName(name string) bool {
	if name == "" || len(name) > 64 || strings.EqualFold(name, "app") {
		return false
	}
	for i, r := range name {
		letter := r < unicode.MaxASCII && (unicode.IsLetter(r) || r == '_')
		if !letter && (i == 0 || !unicode.IsDigit(r)) {
			return false
		}
	}
	return true
}

// formSkeleton i scriptSkeleton to treść nowego okna: od razu poprawny program, który da się uruchomić.
func formSkeleton(name string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<form name="` + name + `" caption="` + name + `">
  <appbar>
    <user/>
    <themes/>
    <close/>
  </appbar>
  <!-- Tu kontrolki okna, np. <edit name="Name" caption="Nazwa"/> -->
</form>
`
}

func scriptSkeleton(name string) string {
	return "// Okno " + name + ".\n\nform [" + name + "];\n"
}

// newUnit tworzy okno: formularz i skrypt o tej nazwie. Gdy program ma odtąd więcej niż jedno okno, a nie ma
// pliku programu, powstaje app.slogic z dotychczasowym oknem jako startowym, bo język wymaga wtedy start
// (ADR 0001 pkt 102). Zwraca nazwy utworzonych plików.
func newUnit(dir, name string) ([]string, error) {
	if !validUnitName(name) {
		return nil, errUnitName
	}
	files, err := list(dir)
	if err != nil {
		return nil, err
	}
	var windows []string
	for _, u := range files.Units {
		if strings.EqualFold(u.Name, name) {
			return nil, fmt.Errorf("okno albo plik o nazwie %s już istnieje", u.Name)
		}
		if u.Form != "" {
			windows = append(windows, u.Name)
		}
	}
	created := []string{name + formSuffix, name + scriptSuffix}
	texts := []string{formSkeleton(name), scriptSkeleton(name)}
	if !files.App && len(windows) == 1 {
		created = append(created, appFile)
		texts = append(texts, "// Plik programu: okno, od którego program zaczyna.\n\nstart ["+windows[0]+"];\n")
	}
	for i, file := range created {
		// O_EXCL: nigdy nie nadpisujemy istniejącego pliku
		f, err := os.OpenFile(filepath.Join(dir, file), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return nil, err
		}
		_, err = f.WriteString(texts[i])
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, err
		}
	}
	return created, nil
}

// save zapisuje plik przez plik tymczasowy i zmianę nazwy, żeby przerwany zapis nie zostawił połowy pliku.
func save(dir, name, text string) error {
	if !editable(name) {
		return fmt.Errorf("pliku %q nie zapisuje się z edytora", name)
	}
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("pliku %s nie ma w katalogu programu", name)
	}
	tmp, err := os.CreateTemp(dir, ".studio-*")
	if err != nil {
		return err
	}
	_, err = tmp.WriteString(text)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), 0o644)
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}
