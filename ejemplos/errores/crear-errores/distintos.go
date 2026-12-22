package main

import (
	"errors"
	"fmt"
)

func main() {
	a := errors.New("vacío")
	b := errors.New("vacío")
	fmt.Println(a == b, a.Error() == b.Error())
}
