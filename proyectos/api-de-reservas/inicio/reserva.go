package main

import (
	"errors"
	"time"
)

var (
	ErrDatos    = errors.New("la reserva necesita una sala y un horario futuro de 4 horas como mucho")
	ErrOcupada  = errors.New("la sala ya está ocupada a esa hora")
	ErrNoExiste = errors.New("esa reserva no existe")
	ErrPermiso  = errors.New("esa reserva no es tuya")
)

type Reserva struct {
	ID     int64     `json:"id"`
	Sala   string    `json:"sala"`
	Dueño  string    `json:"dueño"`
	Inicio time.Time `json:"inicio"`
	Fin    time.Time `json:"fin"`
}

// Validar comprueba los datos. Recibe la hora actual para poder probarla.
func (r Reserva) Validar(ahora time.Time) error {
	// Paso 1: escribe aquí
	return nil
}
