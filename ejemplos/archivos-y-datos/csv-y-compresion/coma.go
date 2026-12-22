package main

import (
	"encoding/csv"
	"fmt"
	"strings"
)

func main() {
	r := csv.NewReader(strings.NewReader("\"Pérez, Ana\",30\n"))
	fila, _ := r.Read()
	fmt.Println(len(fila), fila[0])
}
