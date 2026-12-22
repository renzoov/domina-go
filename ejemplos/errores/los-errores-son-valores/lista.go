package main

import (
	"fmt"
	"strconv"
)

func main() {
	var fallos []error
	for _, t := range []string{"5", "x", "7", "y"} {
		if _, err := strconv.Atoi(t); err != nil {
			fallos = append(fallos, err)
		}
	}
	fmt.Println(len(fallos), "fallos")
	fmt.Println(fallos[0])
}
