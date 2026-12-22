package main

import "fmt"

func precio() (total int) {
	defer func() { total += 10 }()
	return 5
}

func main() {
	fmt.Println(precio())
}
