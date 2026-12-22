package main

import "fmt"

type Lista[T any] []T

// Reducir empieza en inicio y aplica f con cada elemento
func (l Lista[T]) Reducir[R any](inicio R, f func(R, T) R) R {
	r := inicio
	for _, x := range l {
		r = f(r, x)
	}
	return r
}

func main() {
	n := Lista[int]{1, 2, 3}
	fmt.Println(n.Reducir("", func(r string, x int) string {
		return r + fmt.Sprint(x) + ";"
	}))
	fmt.Println(n.Reducir(0.5, func(r float64, x int) float64 {
		return r + float64(x)
	}))
}
