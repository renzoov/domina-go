package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, _ := sql.Open("sqlite", ":memory:")
	defer db.Close()
	var nombre string
	var precio int
	fila := db.QueryRow("SELECT 'pan', 250")
	err := fila.Scan(&precio, &nombre)
	fmt.Println(err != nil)
}
