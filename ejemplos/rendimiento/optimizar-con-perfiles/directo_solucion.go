package main

import "fmt"

type Forma interface{ Area() float64 }
type Cuadro struct{ L float64 }
type Circulo struct{ R float64 }

func (c Cuadro) Area() float64  { return c.L * c.L }
func (c Circulo) Area() float64 { return 3 * c.R * c.R }

func Total(fs []Forma) (total float64, atajos int) {
	for _, f := range fs {
		if c, ok := f.(Cuadro); ok {
			total += c.L * c.L
			atajos++
			continue
		}
		total += f.Area()
	}
	return total, atajos
}

func main() {
	fmt.Println(Total([]Forma{Cuadro{2}, Cuadro{3}, Circulo{1}, Cuadro{1}}))
}
