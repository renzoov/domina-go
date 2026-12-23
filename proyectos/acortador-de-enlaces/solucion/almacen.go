package main

import (
	"context"
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"
)

var (
	ErrNoExiste = errors.New("no hay ningún enlace con ese código")
	ErrLleno    = errors.New("no se encontró un código libre")
)

// Almacen guarda los enlaces en SQLite. Inventar da códigos nuevos: las pruebas lo cambian.
type Almacen struct {
	db       *sql.DB
	Inventar func() string
}

// Abrir abre el archivo y crea la tabla la primera vez.
func Abrir(ruta string) (*Almacen, error) {
	db, err := sql.Open("sqlite", ruta)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite solo deja escribir a uno
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS enlaces (
		codigo  TEXT PRIMARY KEY,
		url     TEXT NOT NULL,
		visitas INTEGER NOT NULL DEFAULT 0
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Almacen{db: db, Inventar: Codigo}, nil
}

func (a *Almacen) Cerrar() error { return a.db.Close() }

// Guardar apunta una dirección con un código nuevo. Si el código ya existe, prueba con otro, hasta 5 veces.
func (a *Almacen) Guardar(ctx context.Context, dir string) (string, error) {
	for range 5 {
		codigo := a.Inventar()
		r, err := a.db.ExecContext(ctx, `INSERT INTO enlaces (codigo, url) VALUES (?, ?) ON CONFLICT DO NOTHING`, codigo, dir)
		if err != nil {
			return "", err
		}
		if n, err := r.RowsAffected(); err != nil {
			return "", err
		} else if n == 1 {
			return codigo, nil
		}
	}
	return "", ErrLleno
}

// Visitar da la dirección de un código y suma una visita, todo de una vez.
func (a *Almacen) Visitar(ctx context.Context, codigo string) (string, error) {
	var dir string
	err := a.db.QueryRowContext(ctx, `UPDATE enlaces SET visitas = visitas + 1 WHERE codigo = ? RETURNING url`, codigo).Scan(&dir)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoExiste
	}
	return dir, err
}

// Visitas dice cuántas lleva un código.
func (a *Almacen) Visitas(ctx context.Context, codigo string) (int, error) {
	var n int
	err := a.db.QueryRowContext(ctx, `SELECT visitas FROM enlaces WHERE codigo = ?`, codigo).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNoExiste
	}
	return n, err
}
