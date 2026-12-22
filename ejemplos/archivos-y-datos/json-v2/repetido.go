package main

import (
	"fmt"

	v1 "encoding/json"
	v2 "encoding/json/v2"
)

type Usuario struct {
	Rol string `json:"rol"`
}

func main() {
	datos := []byte(`{"rol":"lector","rol":"admin"}`)
	var a, b Usuario
	fmt.Println(v1.Unmarshal(datos, &a) == nil, a.Rol)
	fmt.Println(v2.Unmarshal(datos, &b) == nil)
}
