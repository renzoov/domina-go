package main

import (
	"errors"
	"fmt"
)

var ErrA = errors.New("a")
var ErrB = errors.New("b")

func main() {
	err := errors.Join(ErrA, ErrB)
	fmt.Println(errors.Is(err, ErrB), err == ErrB)
}
