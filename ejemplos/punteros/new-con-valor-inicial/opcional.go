package main

import (
	"encoding/json"
	"fmt"
)

type Encuesta struct {
	Hijos *int `json:"hijos"`
}

func main() {
	a, _ := json.Marshal(Encuesta{Hijos: new(0)})
	b, _ := json.Marshal(Encuesta{})
	fmt.Println(string(a), string(b))
}
