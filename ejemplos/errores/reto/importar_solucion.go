package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type ErrLinea struct {
	Numero int
	Causa  error
}

func (e *ErrLinea) Error() string { return fmt.Sprintf("línea %d: %v", e.Numero, e.Causa) }

var ErrFormato = errors.New("se esperaba nombre,nota")

func importar(lineas []string) (int, error) {
	buenas := 0
	var fallos []error
	for i, l := range lineas {
		_, nota, ok := strings.Cut(l, ",")
		if !ok {
			fallos = append(fallos, &ErrLinea{i + 1, ErrFormato})
			continue
		}
		if _, err := strconv.Atoi(nota); err != nil {
			fallos = append(fallos, &ErrLinea{i + 1, errors.New("nota inválida")})
			continue
		}
		buenas++
	}
	return buenas, errors.Join(fallos...)
}

func main() {
	n, err := importar([]string{"Ana,9", "Beto", "Caro,x", "Dani,7"})
	fmt.Println(n, "buenas")
	fmt.Println(err)
	if e, ok := errors.AsType[*ErrLinea](err); ok {
		fmt.Println("empieza por la línea", e.Numero)
	}
}
