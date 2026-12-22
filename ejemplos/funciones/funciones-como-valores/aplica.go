package main

import "fmt"

func aplicar(n int, f func(int) int) int {
	return f(f(n))
}

func main() {
	masTres := func(x int) int { return x + 3 }
	fmt.Println(aplicar(10, masTres))
}
