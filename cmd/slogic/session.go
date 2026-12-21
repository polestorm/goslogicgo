//go:build sform

package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/polestorm/goslogicgo/sformbind"
)

// sessionCookie to nazwa ciasteczka z identyfikatorem sesji przeglądarki; sessionIdle to czas, po którym sesja
// bez żądań przepada (osoba loguje się wtedy od nowa).
const (
	sessionCookie = "slogic-session"
	sessionIdle   = 12 * time.Hour
)

// sessions trzyma sesje przeglądarek programu, który loguje osoby (ADR 0001 pkt 150): każda przeglądarka ma
// swoją, rozpoznawaną po ciasteczku. Sesje żyją w pamięci, więc przepadają razem z procesem.
type sessions struct {
	// on: program loguje osoby; bez tego wrap przepuszcza żądania bez ciasteczka (program może zacząć logować
	// po zmianie plików przy -watch)
	on   atomic.Bool
	mu   sync.Mutex
	byID map[string]*browser
	now  func() time.Time
}

type browser struct {
	session *sformbind.Session
	seen    time.Time
}

func newSessions() *sessions { return &sessions{byID: map[string]*browser{}, now: time.Now} }

// owner jest funkcją sform.App.Owner: klucz to identyfikator sesji, wartość to sesja. Żądanie bez znanej sesji
// nie ma właściciela; nie powinno się zdarzyć, bo wrap nadaje sesję przed aplikacją.
func (s *sessions) owner(r *http.Request) (string, any, bool) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return "", nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.byID[c.Value]
	if b == nil {
		return "", nil, false
	}
	return c.Value, b.session, true
}

// wrap nadaje przeglądarce sesję, zanim żądanie trafi do aplikacji, a po zalogowaniu i wylogowaniu wymienia
// identyfikator: ciasteczko podłożone przed zalogowaniem nic potem nie daje.
func (s *sessions) wrap(app http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.on.Load() {
			app.ServeHTTP(w, r)
			return
		}
		id := ""
		if c, err := r.Cookie(sessionCookie); err == nil {
			id = c.Value
		}
		s.mu.Lock()
		now := s.now()
		b := s.byID[id]
		if b != nil && now.Sub(b.seen) > sessionIdle {
			delete(s.byID, id)
			b = nil
		}
		fresh := b == nil
		if fresh {
			for old, o := range s.byID { // porządek przy okazji nowej sesji
				if now.Sub(o.seen) > sessionIdle {
					delete(s.byID, old)
				}
			}
			id = newSessionID()
			b = &browser{session: &sformbind.Session{}}
			s.byID[id] = b
		}
		b.seen = now
		s.mu.Unlock()
		if fresh {
			// żądanie niesie już nowe ciasteczko, żeby aplikacja zobaczyła właściciela od pierwszej strony
			r = r.Clone(r.Context())
			r.Header.Del("Cookie")
			r.AddCookie(&http.Cookie{Name: sessionCookie, Value: id})
			setSessionCookie(w, id)
		}
		app.ServeHTTP(&rotating{ResponseWriter: w, s: s, id: id, b: b}, r)
	})
}

// rotating wymienia identyfikator sesji w odpowiedzi na żądanie, w którym osoba się zalogowała albo
// wylogowała: nagłówki odpowiedzi jeszcze nie wyszły, więc ciasteczko da się ustawić.
type rotating struct {
	http.ResponseWriter
	s    *sessions
	id   string
	b    *browser
	done bool
}

func (w *rotating) rotate() {
	if w.done {
		return
	}
	w.done = true
	if !w.b.session.Changed() {
		return
	}
	id := newSessionID()
	w.s.mu.Lock()
	delete(w.s.byID, w.id)
	w.s.byID[id] = w.b
	w.s.mu.Unlock()
	setSessionCookie(w.ResponseWriter, id)
}

func (w *rotating) WriteHeader(code int) {
	w.rotate()
	w.ResponseWriter.WriteHeader(code)
}

func (w *rotating) Write(p []byte) (int, error) {
	w.rotate()
	return w.ResponseWriter.Write(p)
}

// Flush i Unwrap: strumienie zdarzeń aplikacji potrzebują prawdziwego zapisu pod spodem.
func (w *rotating) Flush() {
	w.rotate()
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *rotating) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func setSessionCookie(w http.ResponseWriter, id string) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: id, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

func newSessionID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err) // bez losowości nie ma bezpiecznej sesji
	}
	return hex.EncodeToString(raw[:])
}
