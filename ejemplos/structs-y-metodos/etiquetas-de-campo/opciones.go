package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Ficha struct {
	Nombre string    `json:"nombre"`
	Edad   int       `json:"edad,omitzero"`
	Alta   time.Time `json:"alta,omitzero"`
}

func main() {
	b, _ := json.Marshal(Ficha{Nombre: "Ana"})
	fmt.Println(string(b))
}
