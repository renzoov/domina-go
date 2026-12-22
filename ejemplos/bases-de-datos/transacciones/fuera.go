package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func main() {
	dir, _ := os.MkdirTemp("", "banco")
	db, _ := sql.Open("sqlite", filepath.Join(dir, "b.db"))
	defer db.Close()
	db.Exec(`CREATE TABLE c (n TEXT, saldo INTEGER); INSERT INTO c VALUES ('ana', 100)`)
	tx, _ := db.Begin()
	db.Exec(`UPDATE c SET saldo = 0`)
	tx.Exec(`DELETE FROM c WHERE n = 'nadie'`)
	tx.Rollback()
	var s int
	db.QueryRow(`SELECT saldo FROM c`).Scan(&s)
	fmt.Println(s)
}
