//go:build sform

package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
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

// Sessions keeps the browser sessions of a program that signs people in (ADR 0001 point 150): every browser has
// one of its own, known by a cookie. They live in memory, so they end with the process.
type Sessions struct {
	// on: program loguje osoby; bez tego wrap przepuszcza żądania bez ciasteczka (program może zacząć logować
	// po zmianie plików przy -watch)
	on   atomic.Bool
	mu   sync.Mutex
	byID map[string]*browser
	now  func() time.Time
	path string
	name string
}

type browser struct {
	session *sformbind.Session
	seen    time.Time
}

// NewSessions makes an empty store. path is the path of the cookie: "/" for a program served at the root, or
// the prefix it is served under, so that its sessions do not mix with the cookies of whatever serves it.
func NewSessions(path string) *Sessions {
	if path == "" {
		path = "/"
	}
	return &Sessions{byID: map[string]*browser{}, now: time.Now, path: path, name: sessionCookie}
}

// For gives the cookie a name of its own, made with key (letters and digits; anything else is left out), so
// that programs a browser reaches under one host name, also on different ports, do not replace each other's
// sessions. Call it before the store serves requests. With an empty key the name stays as it was.
func (s *Sessions) For(key string) {
	clean := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			return r
		}
		return -1
	}, key)
	if clean != "" {
		s.name = sessionCookie + "-" + clean
	}
}

// Use says whether the program signs people in; without it Wrap passes requests through and sets no cookie. A
// program may start to sign people in when its files change, so the tool says it after every build.
func (s *Sessions) Use(used bool) { s.on.Store(used) }

// Owner is the function for sform.App.Owner: the key is the identifier of the session, the value is the
// *sformbind.Session. A request without a known session has no owner; Wrap gives every request one first.
func (s *Sessions) Owner(r *http.Request) (string, any, bool) {
	c, err := r.Cookie(s.name)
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

// Wrap gives the browser a session before the request reaches the application, and a new identifier after a
// person signed in or out: a cookie planted before signing in is worth nothing after it.
func (s *Sessions) Wrap(app http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.on.Load() {
			app.ServeHTTP(w, r)
			return
		}
		id := ""
		if c, err := r.Cookie(s.name); err == nil {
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
			others := r.Cookies()
			r = r.Clone(r.Context())
			r.Header.Del("Cookie")
			r.AddCookie(&http.Cookie{Name: s.name, Value: id})
			for _, c := range others { // cudze ciasteczka zostają, nasze nieznane znika
				if c.Name != s.name {
					r.AddCookie(c)
				}
			}
			s.setCookie(w, id, secure(r))
		}
		app.ServeHTTP(&rotating{ResponseWriter: w, s: s, id: id, b: b, secure: secure(r)}, r)
	})
}

// rotating wymienia identyfikator sesji w odpowiedzi na żądanie, w którym osoba się zalogowała albo
// wylogowała: nagłówki odpowiedzi jeszcze nie wyszły, więc ciasteczko da się ustawić.
type rotating struct {
	http.ResponseWriter
	s    *Sessions
	id   string
	b    *browser
	done bool
	// secure: żądanie przyszło po HTTPS, więc nowe ciasteczko też ma wracać tylko po HTTPS
	secure bool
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
	w.s.setCookie(w.ResponseWriter, id, w.secure)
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

func (s *Sessions) setCookie(w http.ResponseWriter, id string, secure bool) {
	http.SetCookie(w, &http.Cookie{Name: s.name, Value: id, Path: s.path, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
}

// secure mówi, czy przeglądarka rozmawia po HTTPS: wprost albo przez serwer pośredniczący, który zapisał to
// w nagłówku X-Forwarded-Proto. Ciasteczko sesji dostaje wtedy znacznik Secure i nie wyjdzie zwykłym HTTP.
// Po zwykłym HTTP (program na własnej maszynie) znacznika nie ma, bo przeglądarka nie odesłałaby ciasteczka.
// Kto dopisze nagłówek sam, szkodzi tylko sobie: jego przeglądarka nie odda ciasteczka po HTTP.
func secure(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func newSessionID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err) // bez losowości nie ma bezpiecznej sesji
	}
	return hex.EncodeToString(raw[:])
}
