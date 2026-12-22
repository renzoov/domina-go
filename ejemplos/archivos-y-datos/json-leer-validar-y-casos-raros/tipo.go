package main

import (
	"encoding/json"
	"fmt"
)

type Alumno struct {
	Nombre string `json:"nombre"`
	Edad   int    `json:"edad"`
	Activo bool   `json:"activo"`
}

func main() {
	var a Alumno
	err := json.Unmarshal([]byte(`{"nombre":"Ana","edad":"21","activo":true}`), &a)
	fmt.Println(err != nil)
}
