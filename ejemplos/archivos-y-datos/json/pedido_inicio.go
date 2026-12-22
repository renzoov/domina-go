package main

import (
	"encoding/json"
	"fmt"
)

type Pedido struct {
	Cliente   string
	Articulos []string
	Urgente   bool
	Clave     string
}

func main() {
	p := Pedido{"Ana", []string{"pan", "té"}, true, "x9"}
	b, err := json.Marshal(p)
	fmt.Println(string(b), err)
}
