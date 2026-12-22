package main

import (
	"fmt"
	"maps"
)

func main() {
	a := map[string]int{"x": 1}
	b := maps.Clone(a)
	b["x"] = 9
	fmt.Println(a["x"], b["x"])
}
