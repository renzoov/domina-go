package main

import "fmt"

func main() {
	stock := map[string]int{"pan": 0}
	_, a := stock["pan"]
	_, b := stock["leche"]
	fmt.Println(a, b)
}
