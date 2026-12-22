package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"
)

type Sesion struct {
	Correo string
	Fin    time.Time
}

type Sesiones struct {
	mu    sync.Mutex
	datos map[string]Sesion
}

func (s *Sesiones) Quien(r *http.Request, ahora time.Time) (string, bool) {
	c, err := r.Cookie("sesion")
	if err != nil {
		return "", false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ses, ok := s.datos[c.Value]
	if !ok || ahora.After(ses.Fin) {
		return "", false
	}
	return ses.Correo, true
}

func main() {
	ahora := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	s := &Sesiones{datos: map[string]Sesion{
		"abc": {"ana@ejemplo.com", ahora.Add(time.Hour)},
		"vie": {"leo@ejemplo.com", ahora.Add(-time.Hour)},
	}}
	for _, valor := range []string{"abc", "vie", "nada", ""} {
		r := httptest.NewRequest("GET", "/", nil)
		if valor != "" {
			r.AddCookie(&http.Cookie{Name: "sesion", Value: valor})
		}
		fmt.Println(s.Quien(r, ahora))
	}
}
