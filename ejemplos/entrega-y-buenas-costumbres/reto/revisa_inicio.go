package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Clave string

type Informe struct {
	Clave Clave
	Suma  map[string]int
}

func Leer(clave Clave, lineas []string) (Informe, error) {
	inf := Informe{Clave: clave}
	for i, l := range lineas {
		nombre, valor, _ := strings.Cut(l, "=")
		n, _ := strconv.Atoi(valor)
		inf.Suma[nombre] += n
		_ = i
	}
	return inf, nil
}

func main() {
	fmt.Println(Leer("s3creta", []string{"té=3", "", "pan=2", "té=4"}))
	_, err := Leer("s3creta", []string{"té=3", "pan=dos"})
	fmt.Println(err)
}
