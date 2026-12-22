package main

import "fmt"

func describir(x any) {
	fmt.Printf("%v es %T\n", x, x)
}

func main() {
	describir(42)
	describir("hola")
	describir([]int{1, 2})
}
