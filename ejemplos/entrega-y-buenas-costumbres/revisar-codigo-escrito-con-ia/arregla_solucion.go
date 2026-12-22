package main

import (
	"errors"
	"fmt"
	"slices"
)

func Mediana(ns []int) (int, error) {
	if len(ns) == 0 {
		return 0, errors.New("lista vacía")
	}
	copia := slices.Sorted(slices.Values(ns))
	return copia[len(copia)/2], nil
}

func main() {
	datos := []int{9, 1, 5}
	fmt.Println(Mediana(datos))
	fmt.Println(datos)
	fmt.Println(Mediana(nil))
}
