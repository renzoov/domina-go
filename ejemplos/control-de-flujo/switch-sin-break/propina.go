package main

import "fmt"

func main() {
	cuenta := 80
	switch {
	case cuenta < 20:
		fmt.Println("Sin propina")
	case cuenta < 100:
		fmt.Println("Un 10 %:", cuenta/10)
	default:
		fmt.Println("Un 15 %:", cuenta*15/100)
	}
}
