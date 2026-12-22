package main

import (
	"encoding/json"
	"fmt"
)

type Libro struct {
	Titulo string   `json:"titulo"`
	Precio float64  `json:"precio"`
	Temas  []string `json:"temas"`
}

func main() {
	l := Libro{"Rayuela", 12.5, []string{"novela"}}
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(b))
}
