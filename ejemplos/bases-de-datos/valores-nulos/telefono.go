package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, _ := sql.Open("sqlite", ":memory:")
	defer db.Close()
	var tel sql.Null[string]
	if err := db.QueryRow("SELECT NULL").Scan(&tel); err != nil {
		fmt.Println(err)
		return
	}
	if tel.Valid {
		fmt.Println("llamar al", tel.V)
	} else {
		fmt.Println("sin teléfono")
	}

	var texto string
	fmt.Println(db.QueryRow("SELECT NULL").Scan(&texto) != nil)
}
