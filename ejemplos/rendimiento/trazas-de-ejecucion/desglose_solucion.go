package main

import "fmt"

type Evento struct {
	Ms     int
	Estado string
}

func Desglose(es []Evento, fin int) map[string]int {
	t := map[string]int{}
	for i, e := range es {
		hasta := fin
		if i+1 < len(es) {
			hasta = es[i+1].Ms
		}
		t[e.Estado] += hasta - e.Ms
	}
	return t
}

func main() {
	fmt.Println(Desglose([]Evento{
		{0, "lista"}, {3, "corre"}, {5, "espera"}, {95, "lista"}, {96, "corre"},
	}, 100))
}
