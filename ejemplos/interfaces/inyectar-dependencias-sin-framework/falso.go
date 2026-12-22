package main

import "fmt"

type Reloj interface{ Hora() int }

type RelojFijo int

func (r RelojFijo) Hora() int { return int(r) }

func saludo(r Reloj) string {
	if r.Hora() < 12 {
		return "Buenos días"
	}
	return "Buenas tardes"
}

func main() {
	fmt.Println(saludo(RelojFijo(9)))
	fmt.Println(saludo(RelojFijo(16)))
}
