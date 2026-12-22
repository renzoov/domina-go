package main

import "fmt"

func main() {
	edades := map[string]int{}
	edades["ana"] = 31
	edades["beto"] = 27
	edades["ana"] = 32
	fmt.Println(edades["ana"])
	fmt.Println(edades["zoe"])
	fmt.Println(len(edades))
}
