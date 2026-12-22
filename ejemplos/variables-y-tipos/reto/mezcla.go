package main

import "fmt"

const iva = 18

func main() {
	var total int
	total += 200
	fmt.Println(total * iva / 100)
}
