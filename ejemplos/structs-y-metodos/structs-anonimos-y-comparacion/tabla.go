package main

import "fmt"

func main() {
	casos := []struct {
		texto  string
		espera int
	}{
		{"sol", 3},
		{"", 0},
		{"luna", 4},
	}
	for _, c := range casos {
		fmt.Println(c.texto, len(c.texto) == c.espera)
	}
}
