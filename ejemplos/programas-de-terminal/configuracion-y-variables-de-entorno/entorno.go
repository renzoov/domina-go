package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
)

type Config struct {
	Puerto string
	Datos  string
}

func cargar() (Config, error) {
	c := Config{
		Puerto: cmp.Or(os.Getenv("PUERTO"), "8080"),
		Datos:  os.Getenv("BASE_DE_DATOS"),
	}
	if c.Datos == "" {
		return Config{}, errors.New("falta BASE_DE_DATOS")
	}
	return c, nil
}

func main() {
	os.Setenv("BASE_DE_DATOS", "tienda.db")
	fmt.Println(cargar())
}
