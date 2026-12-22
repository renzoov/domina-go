package main

import "fmt"

type Config struct {
	Puerto int
	Clave  string
}

func cargar(leer func(string) string) (Config, error) {
	c := Config{Puerto: 8080}
	// Si leer("PUERTO") trae algo, conviértelo a número.
	// Si leer("CLAVE") está vacía: errors.New("falta CLAVE")
	return c, nil
}

func main() {
	entorno := map[string]string{"CLAVE": "x1", "PUERTO": "9000"}
	fmt.Println(cargar(func(k string) string { return entorno[k] }))
	fmt.Println(cargar(func(string) string { return "" }))
}
