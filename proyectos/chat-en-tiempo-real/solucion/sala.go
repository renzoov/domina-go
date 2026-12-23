package main

import (
	"sync"
	"unicode/utf8"
)

const (
	recuerda = 20 // mensajes que ve quien acaba de entrar
	aguanta  = 32 // mensajes que puede tener pendientes cada persona
)

// Cliente es una persona dentro de la sala. Lo que se le manda sale por Salida; si se cierra, está fuera.
type Cliente struct {
	Nombre string
	Salida chan Mensaje
}

type Sala struct {
	mu       sync.Mutex
	clientes map[*Cliente]bool
	ultimos  []Mensaje
}

func NuevaSala() *Sala { return &Sala{clientes: map[*Cliente]bool{}} }

// Entrar añade a alguien y le deja en Salida los últimos mensajes. No puede haber dos con el mismo nombre.
func (s *Sala) Entrar(nombre string) (*Cliente, error) {
	if n := utf8.RuneCountInString(nombre); n == 0 || n > 20 {
		return nil, ErrNombre
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.clientes {
		if c.Nombre == nombre {
			return nil, ErrNombre
		}
	}
	c := &Cliente{Nombre: nombre, Salida: make(chan Mensaje, aguanta)}
	for _, m := range s.ultimos {
		c.Salida <- m // caben: recuerda es menor que aguanta
	}
	s.clientes[c] = true
	return c, nil
}

// Salir saca a alguien y cierra su Salida. Llamarla dos veces no pasa nada.
func (s *Sala) Salir(c *Cliente) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.clientes[c] {
		delete(s.clientes, c)
		close(c.Salida)
	}
}

// Difundir manda un mensaje a todos sin esperar a nadie. Quien tiene su Salida llena, queda fuera.
func (s *Sala) Difundir(m Mensaje) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ultimos = append(s.ultimos, m)
	if len(s.ultimos) > recuerda {
		s.ultimos = s.ultimos[1:]
	}
	for c := range s.clientes {
		select {
		case c.Salida <- m:
		default: // no lee: fuera, para no frenar a los demás
			delete(s.clientes, c)
			close(c.Salida)
		}
	}
}
