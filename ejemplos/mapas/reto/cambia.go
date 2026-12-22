package main

import "fmt"

func sumar(m map[string]int) {
	m["total"] += 5
}

func main() {
	m := map[string]int{}
	sumar(m)
	sumar(m)
	fmt.Println(m)
}
