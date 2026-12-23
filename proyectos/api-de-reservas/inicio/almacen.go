package main

import (
	"context"
	"database/sql"
	"errors"
	"time"

	_ "modernc.org/sqlite"
)

type Almacen struct{ db *sql.DB }

// Abrir abre el archivo y crea la tabla la primera vez. Las horas se guardan como segundos.
func Abrir(ruta string) (*Almacen, error) {
	db, err := sql.Open("sqlite", ruta)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite solo deja escribir a uno
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS reservas (
		id     INTEGER PRIMARY KEY,
		sala   TEXT NOT NULL,
		dueño  TEXT NOT NULL,
		inicio INTEGER NOT NULL,
		fin    INTEGER NOT NULL
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Almacen{db}, nil
}

func (a *Almacen) Cerrar() error { return a.db.Close() }

// Reservar guarda la reserva si la sala está libre. Da la reserva con su número, o ErrOcupada.
func (a *Almacen) Reservar(ctx context.Context, r Reserva) (Reserva, error) {
	// Paso 2: escribe aquí
	return Reserva{}, nil
}

// Buscar da una reserva por su número.
func (a *Almacen) Buscar(ctx context.Context, id int64) (Reserva, error) {
	var inicio, fin int64
	r := Reserva{ID: id}
	err := a.db.QueryRowContext(ctx, `SELECT sala, dueño, inicio, fin FROM reservas WHERE id = ?`, id).Scan(&r.Sala, &r.Dueño, &inicio, &fin)
	if errors.Is(err, sql.ErrNoRows) {
		return Reserva{}, ErrNoExiste
	}
	r.Inicio, r.Fin = time.Unix(inicio, 0).UTC(), time.Unix(fin, 0).UTC()
	return r, err
}

// Borrar quita una reserva.
func (a *Almacen) Borrar(ctx context.Context, id int64) error {
	_, err := a.db.ExecContext(ctx, `DELETE FROM reservas WHERE id = ?`, id)
	return err
}
