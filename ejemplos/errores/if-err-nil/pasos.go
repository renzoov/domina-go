package main

import (
	"fmt"
	"strconv"
)

func doble(texto string) (int, error) {
	n, err := strconv.Atoi(texto)
	if err != nil {
		return 0, err
	}
	n = n * 2
	return n, nil
}

func main() {
	fmt.Println(doble("21"))
}
