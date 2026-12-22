package main

import "fmt"

func main() {
	edades := map[string]int{}
	var ciudades map[string]string
	edades["ana"] = 31
	fmt.Println(ciudades["ana"] == "")
	ciudades["ana"] = "Lima"
	fmt.Println(edades, ciudades)
}
