package main

import "fmt"

func doble[T ~int | ~float64](x T) T { return x * 2 }

func aplicar(l []int, f func(int) int) {
	for i := range l {
		l[i] = f(l[i])
	}
}

func main() {
	l := []int{1, 2, 3}
	aplicar(l, doble)
	fmt.Println(l)
}
