package main

import "fmt"

// <
type Lista[T any] []T

func (l Lista[T]) Cambia[R any](f func(T) R) Lista[R] {
	var r Lista[R]
	for _, x := range l {
		r = append(r, f(x))
	}
	return r
}

//>

func main() {
	largos := Lista[string]{"Go", "hola"}.Cambia(func(s string) int { return len(s) })
	fmt.Println(largos)
}
