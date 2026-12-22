package main

import "fmt"

type Evento struct {
	Ms     int
	Estado string
}

func Desglose(es []Evento, fin int) map[string]int {
	return nil
}

func main() {
	fmt.Println(Desglose([]Evento{
		{0, "lista"}, {3, "corre"}, {5, "espera"}, {95, "lista"}, {96, "corre"},
	}, 100))
}
