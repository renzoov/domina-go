package main

import "fmt"

type Lista[T any] []T

func (l Lista[T]) Filtrar(sirve func(T) bool) Lista[T] {
	var s Lista[T]
	for _, x := range l {
		if sirve(x) {
			s = append(s, x)
		}
	}
	return s
}

func (l Lista[T]) Transformar[U any](f func(T) U) Lista[U] {
	var s Lista[U]
	for _, x := range l {
		s = append(s, f(x))
	}
	return s
}

func main() {
	palabras := Lista[string]{"sol", "elefante", "mar"}
	largos := palabras.
		Filtrar(func(s string) bool { return len(s) < 5 }).
		Transformar(func(s string) int { return len(s) * 10 })
	fmt.Println(largos)
}
