package main

import "fmt"

func main() {
	defer fmt.Println("uno")
	defer fmt.Println("dos")
	fmt.Println("tres")
}
