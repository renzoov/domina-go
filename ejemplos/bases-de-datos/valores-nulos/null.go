package main

import (
	"database/sql"
	"fmt"
)

func main() {
	var a sql.Null[string]
	b := sql.Null[string]{V: "", Valid: true}
	fmt.Println(a.Valid, b.Valid, a.V == b.V)
}
