package main

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func Crear(db *sql.DB, correo string) error {
	_, err := db.Exec(`INSERT INTO clientes (correo) VALUES (?)`, correo)
	return err
}

func abrir(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`CREATE TABLE clientes (correo TEXT UNIQUE)`); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestCrearDuplicado(t *testing.T) {
	db := abrir(t)
	if err := Crear(db, "ana@ejemplo.com"); err != nil {
		t.Fatal(err)
	}
	if err := Crear(db, "ana@ejemplo.com"); err == nil {
		t.Error("la base debía rechazar el correo repetido")
	}
}
