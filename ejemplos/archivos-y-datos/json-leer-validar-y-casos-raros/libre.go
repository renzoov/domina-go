package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var m map[string]any
	json.Unmarshal([]byte(`{"id": 7, "etiquetas": ["a", "b"]}`), &m)
	fmt.Printf("%T %v\n", m["id"], m["etiquetas"])
}
