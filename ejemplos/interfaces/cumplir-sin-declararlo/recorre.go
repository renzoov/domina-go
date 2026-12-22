package main

import "fmt"

type Figura interface{ Area() int }

type Cuadro struct{ L int }
type Rect struct{ A, B int }

func (c Cuadro) Area() int { return c.L * c.L }
func (r Rect) Area() int   { return r.A * r.B }

func main() {
	total := 0
	for _, f := range []Figura{Cuadro{3}, Rect{2, 5}} {
		total += f.Area()
	}
	fmt.Println(total)
}
