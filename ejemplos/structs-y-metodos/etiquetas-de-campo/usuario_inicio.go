package main

import (
	"encoding/json"
	"fmt"
)

type Usuario struct {
	ID     int
	Correo string
	Clave  string
}

func main() {
	b, _ := json.Marshal(Usuario{7, "ana@correo.com", "secreta"})
	fmt.Println(string(b))
}
