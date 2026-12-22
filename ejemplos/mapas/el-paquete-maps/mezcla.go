package main

import (
	"fmt"
	"maps"
)

func main() {
	base := map[string]int{"a": 1, "b": 2}
	maps.Copy(base, map[string]int{"b": 20, "c": 30})
	fmt.Println(base)
}
