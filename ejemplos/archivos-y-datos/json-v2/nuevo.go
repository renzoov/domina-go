package main

import (
	"encoding/json/v2"
	"fmt"
)

type Carrito struct {
	Dueno string   `json:"dueno"`
	Cosas []string `json:"cosas"`
	Nota  string   `json:"nota,omitzero"`
}

func main() {
	b, err := json.Marshal(Carrito{Dueno: "Ana & Luis"})
	fmt.Println(string(b), err)
}
