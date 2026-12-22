package main

import "fmt"

func main() {
	if n := 8; n%2 == 0 {
		fmt.Println(n, "es par")
	}
	fmt.Println(n)
}
