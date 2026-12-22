package main

import (
	"encoding/json"
	"fmt"
)

type Pedido struct {
	Cliente   string   `json:"cliente"`
	Articulos []string `json:"articulos"`
	Urgente   bool     `json:"urgente"`
	Clave     string   `json:"-"`
}

func main() {
	p := Pedido{"Ana", []string{"pan", "té"}, true, "x9"}
	b, err := json.Marshal(p)
	fmt.Println(string(b), err)
}
