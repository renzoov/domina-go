package main

import "fmt"

func main() {
	for i := 1; i <= 5; i++ {
		switch {
		case i%3 == 0:
			fmt.Print("fizz ")
		case i%5 == 0:
			fmt.Print("buzz ")
		default:
			fmt.Print(i, " ")
		}
	}
	fmt.Println()
}
