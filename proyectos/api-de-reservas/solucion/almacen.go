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
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return Reserva{}, err
	}
	defer tx.Rollback() // después de Commit no hace nada

	var choques int
	// Dos horarios se pisan si cada uno empieza antes de que acabe el otro
	err = tx.QueryRowContext(ctx, `SELECT count(*) FROM reservas WHERE sala = ? AND inicio < ? AND fin > ?`, r.Sala, r.Fin.Unix(), r.Inicio.Unix()).Scan(&choques)
	if err != nil {
		return Reserva{}, err
	}
	if choques > 0 {
		return Reserva{}, ErrOcupada
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO reservas (sala, dueño, inicio, fin) VALUES (?, ?, ?, ?)`, r.Sala, r.Dueño, r.Inicio.Unix(), r.Fin.Unix())
	if err != nil {
		return Reserva{}, err
	}
	if r.ID, err = res.LastInsertId(); err != nil {
		return Reserva{}, err
	}
	return r, tx.Commit()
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
