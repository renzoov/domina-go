package main

import (
	"fmt"
	"strconv"
)

func guardar() error {
	var err error
	if true {
		_, err := strconv.Atoi("x")
		_ = err
	}
	return err
}

func main() {
	fmt.Println(guardar())
}
