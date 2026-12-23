package main

import (
	"errors"
	"slices"
	"strings"
)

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
	texto = strings.TrimSpace(texto)
	if texto == "" {
		return Tarea{}, ErrVacia
	}
	l.Ultimo++
	t := Tarea{ID: l.Ultimo, Texto: texto}
	l.Tareas = append(l.Tareas, t)
	return t, nil
}

// Marcar cambia una tarea: si estaba pendiente, queda hecha, y al revés.
func (l *Lista) Marcar(id int) error {
	for i := range l.Tareas {
		if l.Tareas[i].ID == id {
			l.Tareas[i].Hecha = !l.Tareas[i].Hecha
			return nil
		}
	}
	return ErrNoExiste
}

// Borrar quita una tarea.
func (l *Lista) Borrar(id int) error {
	i := slices.IndexFunc(l.Tareas, func(t Tarea) bool { return t.ID == id })
	if i < 0 {
		return ErrNoExiste
	}
	l.Tareas = slices.Delete(l.Tareas, i, i+1)
	return nil
}
