package main

import "fmt"

func main() {
	nota := 7
	if nota >= 9 {
		fmt.Println("excelente")
	} else if nota >= 5 {
		fmt.Println("aprobado")
	} else {
		fmt.Println("a repasar")
	}
}
