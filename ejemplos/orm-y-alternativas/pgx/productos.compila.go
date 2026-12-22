package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Producto struct {
	ID     int
	Nombre string
	Precio int
	Temas  []string // una lista de PostgreSQL, tal cual
}

func main() {
	ctx := context.Background()
	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()

	var id int
	err = db.QueryRow(ctx,
		`INSERT INTO productos (nombre, precio, temas) VALUES ($1, $2, $3) RETURNING id`,
		"té", 250, []string{"bebida", "hoja"}).Scan(&id)
	if err != nil {
		fmt.Println(err)
		return
	}

	filas, _ := db.Query(ctx,
		`SELECT id, nombre, precio, temas FROM productos WHERE precio <= $1 ORDER BY precio`, 300)
	lista, err := pgx.CollectRows(filas, pgx.RowToStructByName[Producto])
	fmt.Println(id, lista, err)
}
