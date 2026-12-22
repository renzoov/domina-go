package main

import "fmt"

type ErrorRango struct{ N int }

func (e *ErrorRango) Error() string { return fmt.Sprint("fuera de rango: ", e.N) }

func validar(n int) error {
	var err *ErrorRango
	if n > 10 {
		err = &ErrorRango{n}
	}
	return err
}

func main() {
	fmt.Println(validar(5) == nil)
	fmt.Println(validar(50) == nil)
}
