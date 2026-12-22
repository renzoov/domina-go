package main

import (
	"encoding/json"
	"fmt"
)

type Cuenta struct {
	Titular string
	saldo   int
}

func main() {
	b, _ := json.Marshal(Cuenta{"Ana", 500})
	fmt.Println(string(b))
}
