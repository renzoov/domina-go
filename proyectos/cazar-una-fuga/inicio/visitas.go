package main

import (
	"sync"
	"time"
)

const ventana = 5 * time.Second

// Visitas cuenta cuántas veces ha entrado cada dirección en los últimos 5 segundos.
type Visitas struct {
	mu    sync.Mutex
	porIP map[string][]time.Time
}

func NuevasVisitas() *Visitas { return &Visitas{porIP: map[string][]time.Time{}} }

// Apuntar añade una visita y da cuántas lleva esa dirección.
func (v *Visitas) Apuntar(ip string) int {
	v.mu.Lock()
	defer v.mu.Unlock()
	ahora := time.Now()
	v.porIP[ip] = append(recientes(v.porIP[ip], ahora), ahora)
	return len(v.porIP[ip])
}

func recientes(horas []time.Time, ahora time.Time) []time.Time {
	for len(horas) > 0 && ahora.Sub(horas[0]) >= ventana {
		horas = horas[1:]
	}
	return horas
}
