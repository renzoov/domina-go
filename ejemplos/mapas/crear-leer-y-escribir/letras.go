package main

import "fmt"

func main() {
	veces := map[rune]int{}
	for _, letra := range "banana" {
		veces[letra]++
	}
	fmt.Println(veces['a'], veces['n'], veces['b'])
}
