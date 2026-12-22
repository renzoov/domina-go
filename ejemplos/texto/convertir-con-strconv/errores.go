package main

import (
	"fmt"
	"strconv"
)

func main() {
	for _, texto := range []string{"42", "12.5", "99999999999999999999"} {
		n, err := strconv.Atoi(texto)
		if err != nil {
			fmt.Println("mal:", err)
			continue
		}
		fmt.Println("bien:", n)
	}
}
