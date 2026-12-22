package main

import "fmt"

func main() {
	for i := range 6 {
		if i%2 == 0 {
			continue
		}
		fmt.Print(i, " ")
	}
	fmt.Println()
}
