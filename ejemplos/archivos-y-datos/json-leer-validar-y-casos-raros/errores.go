package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Alumno struct {
	Edad int `json:"edad"`
}

func main() {
	for _, t := range []string{`{"edad":"x"}`, `{"edad":`} {
		var a Alumno
		err := json.Unmarshal([]byte(t), &a)
		if e, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
			fmt.Println("tipo equivocado en", e.Field)
		} else if err != nil {
			fmt.Println("no es JSON válido")
		}
	}
}
