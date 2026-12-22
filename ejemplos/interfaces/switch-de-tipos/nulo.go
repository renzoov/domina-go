package main

import (
	"errors"
	"fmt"
)

func ver(x any) string {
	switch x.(type) {
	case nil:
		return "nada"
	case error:
		return "error"
	}
	return "otro"
}

func main() {
	fmt.Println(ver(nil), ver(errors.New("x")), ver(1))
}
