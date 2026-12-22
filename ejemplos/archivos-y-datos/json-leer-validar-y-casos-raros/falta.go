package main

import (
	"encoding/json"
	"fmt"
)

type Producto struct {
	Nombre string   `json:"nombre"`
	Precio *float64 `json:"precio"`
}

func main() {
	var a, b Producto
	json.Unmarshal([]byte(`{"nombre":"pan"}`), &a)
	json.Unmarshal([]byte(`{"nombre":"aire","precio":0}`), &b)
	fmt.Println(a.Precio == nil, *b.Precio)
}
