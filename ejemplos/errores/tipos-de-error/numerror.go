package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	_, err := strconv.Atoi("12x")
	if e, ok := errors.AsType[*strconv.NumError](err); ok {
		fmt.Println("función:", e.Func)
		fmt.Println("texto:", e.Num)
		fmt.Println("causa:", e.Err)
	}
}
