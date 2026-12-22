package main

import (
	"encoding/json"
	"fmt"
	"uuid"
)

type Cliente struct {
	ID     uuid.UUID `json:"id"`
	Nombre string    `json:"nombre"`
}

func main() {
	c := Cliente{uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"), "Ana"}
	b, _ := json.Marshal(c)
	fmt.Println(string(b))
}
