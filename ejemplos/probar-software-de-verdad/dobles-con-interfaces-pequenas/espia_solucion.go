package main

import (
	"errors"
	"fmt"
)

type Correo interface {
	Enviar(a, texto string) error
}

func Avisar(c Correo, clientes []string) int {
	fallos := 0
	for _, x := range clientes {
		if err := c.Enviar(x, "tu pedido salió"); err != nil {
			fallos++
		}
	}
	return fallos
}

type espia struct {
	enviados []string
	err      error
}

func (e *espia) Enviar(a, texto string) error {
	if e.err != nil {
		return e.err
	}
	e.enviados = append(e.enviados, a)
	return nil
}

func main() {
	e := &espia{}
	fmt.Println(Avisar(e, []string{"ana", "beto"}), e.enviados)
	roto := &espia{err: errors.New("sin red")}
	fmt.Println(Avisar(roto, []string{"ana"}), len(roto.enviados))
}
