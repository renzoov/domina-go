package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	var datos any
	json.Unmarshal([]byte(`{"nombre":"Ana","edad":31}`), &datos)
	fmt.Printf("%T\n", datos)
	fmt.Println(datos)
}
