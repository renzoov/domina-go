package main

import "fmt"

func main() {
	total := 0
	for range 5 {
		total += 2
	}
	fmt.Println(total)
}
