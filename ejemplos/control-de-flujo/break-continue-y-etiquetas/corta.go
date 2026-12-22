package main

import "fmt"

func main() {
	suma := 0
	for i := 1; i <= 10; i++ {
		if i == 4 {
			break
		}
		suma += i
	}
	fmt.Println(suma)
}
