package main

import (
	"encoding/json"
	"fmt"
)

type Libro struct {
	Titulo  string `json:"titulo"`
	Paginas int    `json:"-"`
}

func main() {
	b, _ := json.Marshal(Libro{"Go", 300})
	fmt.Println(string(b))
}
