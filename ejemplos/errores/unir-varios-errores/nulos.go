package main

import (
	"errors"
	"fmt"
)

func main() {
	err := errors.Join(nil, nil)
	fmt.Println(err == nil)
	err = errors.Join(nil, errors.New("a"), errors.New("b"))
	fmt.Println(err)
}
