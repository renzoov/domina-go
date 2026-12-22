package main

import (
	"fmt"
	"slices"
)

func Mediana(ns []int) (int, error) {
	slices.Sort(ns)
	return ns[len(ns)/2], nil
}

func main() {
	datos := []int{9, 1, 5}
	fmt.Println(Mediana(datos))
	fmt.Println(datos)
	fmt.Println(Mediana(nil))
}
