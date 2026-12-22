package main

import "fmt"

func main() {
	precios := map[string]int{
		"pan":  120,
		"café": 350,
	}
	precios["jugo"] = 275

	fmt.Println(precios["café"])
	fmt.Println(precios)
}
