package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, _ := sql.Open("sqlite", ":memory:")
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.Exec(`CREATE TABLE clientes (nombre TEXT); INSERT INTO clientes VALUES ('Ana'), ('Beto')`)

	malo := "x' OR '1'='1"
	var pegando, seguro int
	db.QueryRow("SELECT count(*) FROM clientes WHERE nombre = '" + malo + "'").Scan(&pegando)
	db.QueryRow("SELECT count(*) FROM clientes WHERE nombre = ?", malo).Scan(&seguro)
	fmt.Println("pegando:", pegando, "con parámetro:", seguro)
}
