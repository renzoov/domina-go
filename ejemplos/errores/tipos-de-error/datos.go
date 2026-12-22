package main

import (
	"errors"
	"fmt"
)

type ErrHTTP struct{ Codigo int }

func (e *ErrHTTP) Error() string { return fmt.Sprint("código ", e.Codigo) }

func main() {
	err := fmt.Errorf("pedir datos: %w", &ErrHTTP{404})
	if e, ok := errors.AsType[*ErrHTTP](err); ok {
		fmt.Println(e.Codigo + 1)
	}
}
