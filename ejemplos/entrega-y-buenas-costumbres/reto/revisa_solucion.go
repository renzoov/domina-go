package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Clave string

func (Clave) String() string { return "***" }

type Informe struct {
	Clave Clave
	Suma  map[string]int
}

func Leer(clave Clave, lineas []string) (Informe, error) {
	inf := Informe{Clave: clave, Suma: map[string]int{}}
	for i, l := range lineas {
		if l == "" {
			continue
		}
		nombre, valor, _ := strings.Cut(l, "=")
		n, err := strconv.Atoi(valor)
		if err != nil {
			return Informe{}, fmt.Errorf("línea %d: %w", i+1, err)
		}
		inf.Suma[nombre] += n
	}
	return inf, nil
}

func main() {
	fmt.Println(Leer("s3creta", []string{"té=3", "", "pan=2", "té=4"}))
	_, err := Leer("s3creta", []string{"té=3", "pan=dos"})
	fmt.Println(err)
}
