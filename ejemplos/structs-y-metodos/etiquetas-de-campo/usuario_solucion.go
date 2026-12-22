package main

import (
	"encoding/json"
	"fmt"
)

type Usuario struct {
	ID     int    `json:"id"`
	Correo string `json:"correo"`
	Clave  string `json:"-"`
}

func main() {
	b, _ := json.Marshal(Usuario{7, "ana@correo.com", "secreta"})
	fmt.Println(string(b))
}
