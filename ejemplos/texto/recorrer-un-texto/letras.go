package main

import "fmt"

func main() {
	for i, letra := range "año" {
		fmt.Println(i, string(letra))
	}
}
