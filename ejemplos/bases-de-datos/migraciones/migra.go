package main

import (
	"database/sql"
	"fmt"
	"io/fs"
	"testing/fstest"

	_ "modernc.org/sqlite"
)

func Migrar(db *sql.DB, archivos fs.FS) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS migraciones (nombre TEXT PRIMARY KEY)`); err != nil {
		return err
	}
	lista, err := fs.Glob(archivos, "*.sql") // ya viene en orden
	if err != nil {
		return err
	}
	for _, nombre := range lista {
		if err := aplicar(db, archivos, nombre); err != nil {
			return fmt.Errorf("%s: %w", nombre, err)
		}
	}
	return nil
}

func aplicar(db *sql.DB, archivos fs.FS, nombre string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var hecha int
	if err := tx.QueryRow(`SELECT count(*) FROM migraciones WHERE nombre = ?`, nombre).Scan(&hecha); err != nil || hecha > 0 {
		return err
	}
	texto, err := fs.ReadFile(archivos, nombre)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(string(texto)); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO migraciones VALUES (?)`, nombre); err != nil {
		return err
	}
	fmt.Println("aplicada", nombre)
	return tx.Commit()
}

func main() {
	db, _ := sql.Open("sqlite", ":memory:")
	defer db.Close()
	db.SetMaxOpenConns(1)
	archivos := fstest.MapFS{ // en tu programa, una carpeta con embed.FS
		"0001_clientes.sql": {Data: []byte(`CREATE TABLE clientes (nombre TEXT)`)},
		"0002_telefono.sql": {Data: []byte(`ALTER TABLE clientes ADD COLUMN telefono TEXT`)},
	}
	fmt.Println(Migrar(db, archivos))
	fmt.Println(Migrar(db, archivos)) // la segunda vez, nada que hacer
}
