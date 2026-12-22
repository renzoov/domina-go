package main

import "fmt"

func main() {
	frutas := []string{"uva", "kiwi", "pera"}
	for i := range frutas {
		fmt.Print(i, " ")
	}
	fmt.Println(len(frutas))
}
