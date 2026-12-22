package main

import "fmt"

func absoluto(n int) int {
	return max(n, -n)
}

func main() {
	casos := []struct {
		entrada int
		espera  int
	}{
		{5, 5},
		{0, 0},
		{-4, 4},
	}
	for _, c := range casos {
		fmt.Println(c.entrada, absoluto(c.entrada) == c.espera)
	}
}
