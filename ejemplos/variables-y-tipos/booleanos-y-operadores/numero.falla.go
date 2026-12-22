package main

import "fmt"

func main() {
	activo := true
	total := 5
	fmt.Println(activo && total > 3)
	fmt.Println(activo && total)
}
