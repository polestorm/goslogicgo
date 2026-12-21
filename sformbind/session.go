//go:build sform

package sformbind

import (
	"fmt"
	"strings"
	"sync"

	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/goslogicgo/check"
)

// Session is who uses one browser of a program: nobody, or the person the script signed in with login. The
// tool that serves a program whose check.Loaded says Sessions keeps one Session for every browser and returns
// it as the value of sform.App.Owner; a program served without them runs no login, logout or user.
type Session struct {
	mu      sync.Mutex
	key     any // int64 albo string; nil, gdy nikt nie jest zalogowany
	name    string
	changed bool
}

// User returns the key and the name of the person who is signed in; the key is nil when nobody is.
func (s *Session) User() (key any, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.key, s.name
}

// Changed reports whether a person signed in or out since it was last asked. The tool then gives the browser a
// new session identifier, so that one planted before signing in is worth nothing after it.
func (s *Session) Changed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := s.changed
	s.changed = false
	return changed
}

func (s *Session) set(key any, name string) {
	s.mu.Lock()
	s.key, s.name, s.changed = key, name, true
	s.mu.Unlock()
}

// session oddaje sesję przeglądarki, do której należy okno.
func (a *window) session() (*Session, error) {
	s, ok := a.w.Owner().(*Session)
	if !ok || s == nil {
		return nil, fmt.Errorf("the program is served without sessions, so nobody can sign in")
	}
	return s, nil
}

// Login makes the person the user of the browser session and starts the program again for them.
func (a *window) Login(key any, name string) error {
	s, err := a.session()
	if err != nil {
		return err
	}
	s.set(key, name)
	a.w.Restart()
	return nil
}

// Logout signs the person out and starts the program again: with a login window, at that window.
func (a *window) Logout() error {
	s, err := a.session()
	if err != nil {
		return err
	}
	s.set(nil, "")
	a.w.Restart()
	return nil
}

// User returns the person who is signed in in the browser session of the window.
func (a *window) User() (any, string) {
	s, err := a.session()
	if err != nil {
		return nil, ""
	}
	return s.User()
}

// signIn ustawia w aplikacji to, co wynika z osób: nazwę na pasku, właściciela ustawień i strażnika okien.
// start i login to nazwy formularzy tak, jak stoją w plikach.
func signIn(app *sform.App, loaded *check.Loaded, start, login string) {
	person := func(owner any) (any, string) {
		if s, ok := owner.(*Session); ok && s != nil {
			return s.User()
		}
		return nil, ""
	}
	app.User = func(owner any) string {
		_, name := person(owner)
		return name
	}
	// Ustawienia idą za osobą, nie za przeglądarką; bez osoby są wspólne, jak w programie bez logowania.
	app.SettingsOwner = func(owner any) string {
		if key, _ := person(owner); key != nil {
			return fmt.Sprintf("user:%v", key)
		}
		return "local"
	}
	if login == "" {
		return
	}
	app.Guard = func(owner any, form string) string {
		key, _ := person(owner)
		switch {
		case key == nil && !strings.EqualFold(form, login):
			return login
		case key != nil && strings.EqualFold(form, login):
			return start
		}
		return ""
	}
}
