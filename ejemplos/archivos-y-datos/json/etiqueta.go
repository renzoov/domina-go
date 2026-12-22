package main

import (
	"encoding/json"
	"fmt"
)

type Libro struct {
	Titulo string `json:"titulo"`
	Precio int    `json:"precio,omitzero"`
	nota   string
}

func main() {
	b, _ := json.Marshal(Libro{Titulo: "Rayuela", nota: "mía"})
	fmt.Println(string(b))
}
