package main

import "fmt"

type ErrRango struct{ N int }

func (e *ErrRango) Error() string { return fmt.Sprint("fuera de rango: ", e.N) }

func Validar(n int) error {
	var e *ErrRango
	if n > 10 {
		e = &ErrRango{n}
	}
	return e
}

func main() {
	fmt.Println(Validar(5) == nil)
	fmt.Println(Validar(50))
}
