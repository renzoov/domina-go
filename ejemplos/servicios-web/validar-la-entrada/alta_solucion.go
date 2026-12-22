package main

import (
	"fmt"
	"strings"
)

type Alta struct {
	Nombre string
	Edad   int
}

func (a Alta) Validar() map[string]string {
	fallos := map[string]string{}
	if strings.TrimSpace(a.Nombre) == "" {
		fallos["nombre"] = "falta"
	}
	if a.Edad < 18 || a.Edad > 120 {
		fallos["edad"] = "fuera de rango"
	}
	return fallos
}

func main() {
	fmt.Println(Alta{"Ana", 30}.Validar())
	fmt.Println(Alta{"  ", 7}.Validar())
}
