package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // se registra solo
)

func main() {
	db, err := sql.Open("sqlite", "tienda.db")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()

	ctx := context.Background()
	if err := db.PingContext(ctx); err != nil {
		fmt.Println("no contesta:", err)
		return
	}
	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS productos (
		id INTEGER PRIMARY KEY,
		nombre TEXT NOT NULL,
		precio INTEGER NOT NULL)`)
	fmt.Println("tabla lista:", err == nil)
}
