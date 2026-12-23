package main

import "sync"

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
	// Paso 2: escribe aquí
	return &Cliente{Nombre: nombre, Salida: make(chan Mensaje, aguanta)}, nil
}

// Salir saca a alguien y cierra su Salida. Llamarla dos veces no pasa nada.
func (s *Sala) Salir(c *Cliente) {
	// Paso 2: escribe aquí
}

// Difundir manda un mensaje a todos sin esperar a nadie. Quien tiene su Salida llena, queda fuera.
func (s *Sala) Difundir(m Mensaje) {
	// Paso 3: escribe aquí
}
