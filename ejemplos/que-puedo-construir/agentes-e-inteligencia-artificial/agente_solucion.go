package main

import (
	"errors"
	"fmt"
	"strings"
)

type Paso struct{ Herramienta, Dato, Respuesta string }

// Un modelo de mentira, para probar sin gastar
func modelo(charla []string) Paso {
	ultimo := charla[len(charla)-1]
	if n, ok := strings.CutPrefix(ultimo, "resultado: "); ok {
		return Paso{Respuesta: "Quedan " + n + " cajas de té."}
	}
	return Paso{Herramienta: "existencias", Dato: "té"}
}

func Agente(pregunta string, herramientas map[string]func(string) string) (string, error) {
	charla := []string{pregunta}
	for range 5 {
		p := modelo(charla)
		if p.Respuesta != "" {
			return p.Respuesta, nil
		}
		f, ok := herramientas[p.Herramienta]
		if !ok {
			charla = append(charla, "error: no existe "+p.Herramienta)
			continue
		}
		charla = append(charla, "resultado: "+f(p.Dato))
	}
	return "", errors.New("demasiadas vueltas")
}

func main() {
	h := map[string]func(string) string{
		"existencias": func(p string) string { return map[string]string{"té": "12"}[p] },
	}
	fmt.Println(Agente("¿Cuánto té queda?", h))
	fmt.Println(Agente("¿Cuánto té queda?", nil))
}
