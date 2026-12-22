package main

import "fmt"

func Primeros(ns []int) int {
	_ = ns[3] // si este vale, valen los anteriores
	return ns[0] + ns[1] + ns[2] + ns[3]
}

func main() {
	fmt.Println(Primeros([]int{1, 2, 3, 4, 5}))
}
