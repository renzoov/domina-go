package main

import "fmt"

func main() {
	for i := range "año" {
		fmt.Print(i, " ")
	}
	fmt.Println()
}
