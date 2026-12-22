package main

import (
	"fmt"
	"strings"
)

func main() {
	n := 0
	for _, letra := range "murciélago" {
		if strings.ContainsRune("aeiou", letra) {
			n++
		}
	}
	fmt.Println(n)
}
