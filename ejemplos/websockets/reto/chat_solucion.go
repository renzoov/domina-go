package main

import (
	"fmt"
	"slices"
	"sync"
)

type Mensaje struct {
	N     int
	Texto string
}

type Sala struct {
	mu       sync.Mutex
	historia []Mensaje
	clientes map[string]chan Mensaje
}

func (s *Sala) Entrar(nombre string, sitio int) <-chan Mensaje {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := make(chan Mensaje, sitio)
	s.clientes[nombre] = c
	return c
}

func (s *Sala) Publicar(texto string) (echados []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := Mensaje{len(s.historia) + 1, texto}
	s.historia = append(s.historia, m)
	for nombre, c := range s.clientes {
		select {
		case c <- m:
		default:
			close(c)
			delete(s.clientes, nombre)
			echados = append(echados, nombre)
		}
	}
	return echados
}

func (s *Sala) Desde(n int) []Mensaje {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.historia[n:])
}

func main() {
	s := &Sala{clientes: map[string]chan Mensaje{}}
	ana := s.Entrar("ana", 10)
	s.Entrar("beto", 1)
	fmt.Println(s.Publicar("uno"))
	fmt.Println(s.Publicar("dos"))
	fmt.Println(s.Publicar("tres"))
	fmt.Println(len(ana), len(s.clientes))
	fmt.Println(s.Desde(1))
	fmt.Println(s.Desde(3))
}
