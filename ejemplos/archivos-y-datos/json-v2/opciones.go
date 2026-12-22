package main

import (
	"encoding/json/v2"
	"fmt"
)

type Alta struct {
	Nombre string `json:"nombre"`
}

func main() {
	var a Alta
	datos := []byte(`{"NOMBRE":"Ana"}`)
	fmt.Println(json.Unmarshal(datos, &a), a.Nombre == "")
	fmt.Println(json.Unmarshal(datos, &a, json.MatchCaseInsensitiveNames(true)), a.Nombre)
	fmt.Println(json.Unmarshal([]byte(`{"edad":3}`), &a, json.RejectUnknownMembers(true)) != nil)
}
