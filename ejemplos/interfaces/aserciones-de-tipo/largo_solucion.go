package main

import "fmt"

func largo(x any) int {
	if s, ok := x.(string); ok {
		return len(s)
	}
	return -1
}

func main() {
	fmt.Println(largo("hola"), largo(42), largo(""))
}
