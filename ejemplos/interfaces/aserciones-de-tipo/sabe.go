package main

import "fmt"

type Perro struct{}

func (Perro) String() string { return "un perro" }

func texto(x any) string {
	if s, ok := x.(fmt.Stringer); ok {
		return s.String()
	}
	return "no sé describirlo"
}

func main() {
	fmt.Println(texto(Perro{}))
	fmt.Println(texto(3))
}
