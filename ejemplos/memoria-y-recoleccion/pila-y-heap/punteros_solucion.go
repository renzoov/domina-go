package main

import "fmt"

type Libro struct {
	Titulo  string
	Paginas int
}

func Mayor(ls []Libro) (Libro, bool) {
	if len(ls) == 0 {
		return Libro{}, false
	}
	m := ls[0]
	for _, l := range ls[1:] {
		if l.Paginas > m.Paginas {
			m = l
		}
	}
	return m, true
}

func main() {
	fmt.Println(Mayor([]Libro{{"Go", 300}, {"C", 270}}))
	fmt.Println(Mayor(nil))
}
