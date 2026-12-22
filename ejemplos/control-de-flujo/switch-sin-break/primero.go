package main

import "fmt"

func main() {
	n := 15
	switch {
	case n > 10:
		fmt.Println("grande")
	case n > 5:
		fmt.Println("mediano")
	}
}
