package main

import "fmt"

func main() {
	s := "sí"
	for _, letra := range s {
		fmt.Print(string(letra), " ")
	}
	fmt.Println()
	for i := 0; i < len(s); i++ {
		fmt.Print(s[i], " ")
	}
	fmt.Println()
}
