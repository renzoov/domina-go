package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"

	"ejemplos/datos" // el paquete generado
)

func main() {
	db, _ := sql.Open("sqlite", ":memory:")
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.Exec(`CREATE TABLE productos (id INTEGER PRIMARY KEY, nombre TEXT NOT NULL, precio INTEGER NOT NULL)`)

	ctx := context.Background()
	q := datos.New(db)
	for _, p := range []datos.CrearProductoParams{{Nombre: "té", Precio: 250}, {Nombre: "miel", Precio: 900}, {Nombre: "sal", Precio: 90}} {
		if _, err := q.CrearProducto(ctx, p); err != nil {
			fmt.Println(err)
			return
		}
	}
	lista, err := q.BaratosHasta(ctx, 300)
	fmt.Println(lista, err)
}
