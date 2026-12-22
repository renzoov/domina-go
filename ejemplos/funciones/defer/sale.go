package main

import "fmt"

func revisar(n int) {
	defer fmt.Println("adiós", n)
	if n > 5 {
		return
	}
	fmt.Println("pequeño")
}

func main() {
	revisar(9)
	revisar(2)
}
