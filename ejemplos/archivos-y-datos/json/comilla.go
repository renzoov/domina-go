package main

import (
	"encoding/json"
	"fmt"
)

type Persona struct {
	Edad   int    `json:"edad"`
	Nombre string `json: "nombre"`
	Ciudad string `json:"ciudad"`
}

func main() {
	b, _ := json.Marshal(Persona{30, "Ana", "Lima"})
	fmt.Println(string(b))
}
