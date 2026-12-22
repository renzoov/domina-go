package main

import "fmt"

func main() {
	sala := map[string]bool{"ana": true, "beto": true, "caro": true}

	delete(sala, "beto")
	delete(sala, "zoe")
	fmt.Println(len(sala), sala)

	clear(sala)
	fmt.Println(len(sala), sala)
}
