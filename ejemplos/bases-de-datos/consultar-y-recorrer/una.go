package main

import (
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

var ErrNoExiste = errors.New("no existe")

func nombre(db *sql.DB, id int) (string, error) {
	var n string
	err := db.QueryRow(`SELECT nombre FROM productos WHERE id = ?`, id).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("producto %d: %w", id, ErrNoExiste)
	}
	return n, err
}

func main() {
	db, _ := sql.Open("sqlite", ":memory:")
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.Exec(`CREATE TABLE productos (id INTEGER PRIMARY KEY, nombre TEXT);
		INSERT INTO productos VALUES (1, 'pan')`)

	fmt.Println(nombre(db, 1))
	fmt.Println(nombre(db, 9))
}
