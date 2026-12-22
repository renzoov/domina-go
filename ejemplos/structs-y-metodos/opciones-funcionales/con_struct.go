package main

import "fmt"

type Config struct {
	Puerto int
	Titulo string
}

func Nuevo(c Config) string {
	if c.Puerto == 0 {
		c.Puerto = 8080
	}
	return fmt.Sprint(c.Titulo, " en ", c.Puerto)
}

func main() {
	fmt.Println(Nuevo(Config{Titulo: "Web"}))
}
