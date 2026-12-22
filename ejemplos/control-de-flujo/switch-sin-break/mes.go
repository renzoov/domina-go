package main

import "fmt"

func main() {
	mes := 2
	switch mes {
	case 4, 6, 9, 11:
		fmt.Println("30 días")
	case 2:
		fmt.Println("28 o 29 días")
	default:
		fmt.Println("31 días")
	}
}
