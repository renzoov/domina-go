package main

import (
	"encoding/json"
	"fmt"
)

type Producto struct {
	Nombre string `json:"nombre"`
	Precio int    `json:"precio"`
}

func main() {
	datos, _ := json.Marshal(Producto{"pan", 120})
	fmt.Println(string(datos))

	var p Producto
	err := json.Unmarshal([]byte(`{"nombre":"café","precio":350}`), &p)
	fmt.Println(p.Nombre, p.Precio, err)
}
