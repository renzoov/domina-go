package main

import "fmt"

func repetir[T any](x T, n int) []T {
	s := make([]T, n)
	for i := range s {
		s[i] = x
	}
	return s
}

func main() {
	fmt.Println(repetir("eco", 3))
	fmt.Println(repetir[float64](1, 2))
}
