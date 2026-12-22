package main

import "fmt"

func main() {
	var precios map[string]int
	fmt.Println(len(precios))
	fmt.Println(precios["pan"])
	precios["pan"] = 120
}
