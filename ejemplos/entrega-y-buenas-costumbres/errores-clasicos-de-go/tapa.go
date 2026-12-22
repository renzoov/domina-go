package main

import (
	"errors"
	"fmt"
)

func leer() (int, error) { return 0, errors.New("sin datos") }

func main() {
	var err error
	if true {
		n, err := leer()
		_, _ = n, err
	}
	fmt.Println(err)
}
