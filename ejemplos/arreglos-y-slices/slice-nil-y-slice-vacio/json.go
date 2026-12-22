package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var nada []int
	vacia := []int{}

	a, _ := json.Marshal(nada)
	b, _ := json.Marshal(vacia)
	fmt.Println(string(a), string(b))
}
