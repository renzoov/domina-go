package main

import (
	"fmt"
	"net/url"
	"sync/atomic"
)

// Servidor es uno de los que hacen el trabajo. Vivo lo leen y lo cambian muchas goroutines.
type Servidor struct {
	URL  *url.URL
	Vivo atomic.Bool
}

type Grupo struct {
	servidores []*Servidor
	turno      atomic.Uint64
}

// NuevoGrupo prepara los servidores. Al principio, todos se dan por vivos.
func NuevoGrupo(direcciones ...string) (*Grupo, error) {
	g := &Grupo{}
	for _, d := range direcciones {
		u, err := url.Parse(d)
		if err != nil || u.Host == "" {
			return nil, fmt.Errorf("%q no es una dirección como http://localhost:9001", d)
		}
		s := &Servidor{URL: u}
		s.Vivo.Store(true)
		g.servidores = append(g.servidores, s)
	}
	return g, nil
}

// Elegir da el siguiente servidor vivo, por turnos. Si no queda ninguno, da nil.
func (g *Grupo) Elegir() *Servidor {
	n := uint64(len(g.servidores))
	primero := g.turno.Add(1) - 1
	for i := range n {
		if s := g.servidores[(primero+i)%n]; s.Vivo.Load() {
			return s
		}
	}
	return nil
}
