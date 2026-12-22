package main

import (
	"fmt"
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
	return nil
}

func (s *Sala) Publicar(texto string) (echados []string) {
	return nil
}

func (s *Sala) Desde(n int) []Mensaje {
	return nil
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
