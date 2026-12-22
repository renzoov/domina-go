package main

import (
	"errors"
	"fmt"
)

var ErrA = errors.New("a")

func main() {
	err := fmt.Errorf("lote: %w", errors.Join(ErrA, errors.New("b")))
	fmt.Println(errors.Is(err, ErrA), errors.Unwrap(ErrA) == nil)
}
