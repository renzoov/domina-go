package main

import "fmt"

func main() {
	for i := range 3 {
		if i == 2 {
			fmt.Println("último")
		}
	}
	fmt.Println("terminé en", i)
}
