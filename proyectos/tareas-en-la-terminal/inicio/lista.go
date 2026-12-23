package main

import "errors"

var (
	ErrVacia    = errors.New("la tarea no dice nada")
	ErrNoExiste = errors.New("no hay ninguna tarea con ese número")
)

type Tarea struct {
	ID    int    `json:"id"`
	Texto string `json:"texto"`
	Hecha bool   `json:"hecha"`
}

// Lista guarda las tareas y el último número que dio, para no repetirlo nunca.
type Lista struct {
	Ultimo int     `json:"ultimo"`
	Tareas []Tarea `json:"tareas"`
}

// Agregar apunta una tarea al final, sin espacios en las puntas.
func (l *Lista) Agregar(texto string) (Tarea, error) {
	// Paso 1: escribe aquí
	return Tarea{}, nil
}

// Marcar cambia una tarea: si estaba pendiente, queda hecha, y al revés.
func (l *Lista) Marcar(id int) error {
	// Paso 1: escribe aquí
	return nil
}

// Borrar quita una tarea.
func (l *Lista) Borrar(id int) error {
	// Paso 1: escribe aquí
	return nil
}
