package main

import (
	"errors"
	"fmt"
)

func dividir(a, b int) (r int, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = errors.New("división imposible")
		}
	}()
	return a / b, nil
}

func main() {
	fmt.Println(dividir(1, 0))
}
