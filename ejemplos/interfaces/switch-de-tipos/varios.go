package main

import "fmt"

func esNumero(x any) bool {
	switch x.(type) {
	case int, int64, float64:
		return true
	}
	return false
}

func main() {
	fmt.Println(esNumero(3), esNumero(2.5), esNumero("3"))
}
