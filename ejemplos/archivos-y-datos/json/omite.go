package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Tarea struct {
	Nombre string    `json:"nombre"`
	Hecha  bool      `json:"hecha,omitzero"`
	Cuando time.Time `json:"cuando,omitzero"`
}

func main() {
	b, _ := json.Marshal([]Tarea{
		{Nombre: "leer"},
		{"correr", true, time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)},
	})
	fmt.Println(string(b))
}
