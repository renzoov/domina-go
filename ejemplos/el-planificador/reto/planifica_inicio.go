package main

import "fmt"

type Tarea struct{ Queda int }

func Turnos(ps [][]Tarea) int {
	return 0
}

func main() {
	uno := func(ns ...int) (r []Tarea) {
		for _, n := range ns {
			r = append(r, Tarea{n})
		}
		return r
	}
	fmt.Println(Turnos([][]Tarea{uno(3)}))
	fmt.Println(Turnos([][]Tarea{uno(1, 1, 1, 1)}))
	fmt.Println(Turnos([][]Tarea{uno(1, 1, 1, 1), nil}))
	fmt.Println(Turnos([][]Tarea{uno(2, 2, 2, 2), nil, nil, nil}))
}
