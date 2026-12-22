package main

import "fmt"

func main() {
	const enorme = 1 << 100
	fmt.Println(enorme / (1 << 98))
	fmt.Println(enorme)
}
