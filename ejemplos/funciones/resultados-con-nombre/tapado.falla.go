package main

import (
	"fmt"
	"strconv"
)

func leer(texto string) (n int, err error) {
	if texto != "" {
		n, err := strconv.Atoi(texto)
		if err != nil {
			return
		}
		fmt.Println(n)
	}
	return
}

func main() {
	fmt.Println(leer("5"))
}
