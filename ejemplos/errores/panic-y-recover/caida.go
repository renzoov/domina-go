package main

import "fmt"

func c() { panic("¡fuego!") }

func b() {
	defer fmt.Println("b limpia")
	c()
	fmt.Println("b sigue")
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("atrapado:", r)
		}
	}()
	b()
	fmt.Println("main sigue")
}
