package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Producto struct {
	ID     int
	Nombre string
	Precio int
}

func Productos(ctx context.Context, db *sql.DB) ([]Producto, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, nombre, precio FROM productos ORDER BY nombre`)
	if err != nil {
		return nil, fmt.Errorf("listar productos: %w", err)
	}
	defer rows.Close()

	var lista []Producto
	for rows.Next() {
		var p Producto
		if err := rows.Scan(&p.ID, &p.Nombre, &p.Precio); err != nil {
			return nil, err
		}
		lista = append(lista, p)
	}
	return lista, rows.Err()
}

func main() {
	db, _ := sql.Open("sqlite", ":memory:")
	defer db.Close()
	db.SetMaxOpenConns(1) // en memoria, cada conexión sería otra base
	db.Exec(`CREATE TABLE productos (id INTEGER PRIMARY KEY, nombre TEXT, precio INTEGER);
		INSERT INTO productos (nombre, precio) VALUES ('pan', 250), ('té', 500)`)

	fmt.Println(Productos(context.Background(), db))
}
