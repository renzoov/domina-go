package main

import (
	"fmt"
	"strconv"
)

func Sumar(lineas []string) int {
	total := 0
	for _, l := range lineas {
		n, _ := strconv.Atoi(l)
		total += n
	}
	return total
}

func main() {
	fmt.Println(Sumar([]string{"10", "2O", "5"}))
}
