package main

import (
	"encoding/json"
	"fmt"
)

type Alumno struct {
	Nombre string `json:"nombre"`
	Edad   int    `json:"edad"`
}

func main() {
	var a Alumno
	err := json.Unmarshal([]byte(`{"nombre":"Ana","edad":21}`), &a)
	fmt.Println(a.Nombre, a.Edad, err)
}
