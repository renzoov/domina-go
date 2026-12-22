package main

import "fmt"

func main() {
	cuenta := 0
	for i := range 3 {
		for j := range 3 {
			if j > i {
				break
			}
			cuenta++
		}
	}
	fmt.Println(cuenta)
}
