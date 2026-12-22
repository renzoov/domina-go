package main

import "fmt"

func llenar(m map[string]int, l []int) {
	m["x"] = 1
	l[0] = 1
}

func main() {
	m, l := map[string]int{}, []int{0, 0}
	llenar(m, l)
	fmt.Println(m, l)
}
