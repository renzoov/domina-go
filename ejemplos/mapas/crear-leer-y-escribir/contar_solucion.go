package main

import "fmt"

func main() {
	frutas := []string{"uva", "pera", "uva", "kiwi", "uva"}
	veces := map[string]int{}

	for _, f := range frutas {
		veces[f]++
	}

	fmt.Println(veces)
}
