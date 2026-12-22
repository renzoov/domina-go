package main

import "fmt"

func contador() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func main() {
	siguiente := contador()
	fmt.Println(siguiente())
	fmt.Println(siguiente())
	fmt.Println(siguiente())
}
