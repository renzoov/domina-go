package main

import "fmt"

func main() {
	temperaturas := []int{18, 25, 31, 22}
	mayor := temperaturas[0]

	for _, t := range temperaturas {
		if t > mayor {
			mayor = t
		}
	}

	fmt.Println("Máxima:", mayor)
}
