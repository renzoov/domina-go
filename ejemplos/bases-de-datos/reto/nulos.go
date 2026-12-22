package main

import (
	"database/sql"
	"fmt"
)

func main() {
	precios := []sql.Null[int]{{V: 5, Valid: true}, {}, {V: 0, Valid: true}}
	suma, con := 0, 0
	for _, p := range precios {
		if p.Valid {
			suma += p.V
			con++
		}
	}
	fmt.Println(suma, con)
}
