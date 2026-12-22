package main

import "fmt"

type Tarea struct{ Queda int }

func robar(ps [][]Tarea, i int) {
	v := i
	for j := range ps {
		if len(ps[j]) > len(ps[v]) {
			v = j
		}
	}
	n := (len(ps[v]) + 1) / 2
	if v == i || len(ps[v]) < 2 {
		return
	}
	ps[i] = append(ps[i], ps[v][:n]...)
	ps[v] = ps[v][n:]
}

func Turnos(ps [][]Tarea) int {
	for turno := 0; ; turno++ {
		quedan := 0
		for _, cola := range ps {
			quedan += len(cola)
		}
		if quedan == 0 {
			return turno
		}
		for i := range ps {
			if len(ps[i]) == 0 {
				robar(ps, i)
			}
		}
		for i := range ps {
			if len(ps[i]) == 0 {
				continue
			}
			t := ps[i][0]
			ps[i] = ps[i][1:]
			if t.Queda--; t.Queda > 0 {
				ps[i] = append(ps[i], t)
			}
		}
	}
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
