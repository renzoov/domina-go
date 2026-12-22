package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()
	db.SetMaxOpenConns(20)                  // nunca más de 20
	db.SetMaxIdleConns(20)                  // guarda abiertas las que sobran
	db.SetConnMaxLifetime(30 * time.Minute) // y renuévalas

	fmt.Println(db.Stats().MaxOpenConnections)
}
