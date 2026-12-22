package main

import (
	"errors"
	"fmt"
	"strconv"
)

type Config struct {
	Puerto int
	Clave  string
}

func cargar(leer func(string) string) (Config, error) {
	c := Config{Puerto: 8080}
	if v := leer("PUERTO"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("PUERTO: %w", err)
		}
		c.Puerto = n
	}
	c.Clave = leer("CLAVE")
	if c.Clave == "" {
		return Config{}, errors.New("falta CLAVE")
	}
	return c, nil
}

func main() {
	entorno := map[string]string{"CLAVE": "x1", "PUERTO": "9000"}
	fmt.Println(cargar(func(k string) string { return entorno[k] }))
	fmt.Println(cargar(func(string) string { return "" }))
}
