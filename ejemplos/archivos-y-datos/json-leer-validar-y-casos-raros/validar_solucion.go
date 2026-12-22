package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Alta struct {
	Nombre string `json:"nombre"`
	Edad   int    `json:"edad"`
}

var ErrNombre = errors.New("falta el nombre")

func leer(r io.Reader) (Alta, error) {
	var a Alta
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	if err := d.Decode(&a); err != nil {
		return Alta{}, err
	}
	if a.Nombre == "" {
		return Alta{}, ErrNombre
	}
	return a, nil
}

func main() {
	fmt.Println(leer(strings.NewReader(`{"nombre":"Ana","edad":30}`)))
	fmt.Println(leer(strings.NewReader(`{"edad":30}`)))
	_, err := leer(strings.NewReader(`{"nombre":"Eva","edat":30}`))
	fmt.Println(err != nil)
}
