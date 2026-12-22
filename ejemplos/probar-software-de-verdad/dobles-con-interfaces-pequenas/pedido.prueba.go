package main

import (
	"errors"
	"fmt"
	"testing"
)

// Lo que necesito, y nada más. Lo cumple el correo real y también mi doble.
type Correo interface {
	Enviar(a, texto string) error
}

func Confirmar(c Correo, cliente string, total int) error {
	if total <= 0 {
		return errors.New("total no válido")
	}
	return c.Enviar(cliente, fmt.Sprintf("Gracias. Total: %d", total))
}

type correoFalso struct{ textos []string }

func (c *correoFalso) Enviar(_, texto string) error {
	c.textos = append(c.textos, texto)
	return nil
}

func TestConfirmar(t *testing.T) {
	c := &correoFalso{}
	if err := Confirmar(c, "ana", 30); err != nil {
		t.Fatal(err)
	}
	if len(c.textos) != 1 || c.textos[0] != "Gracias. Total: 30" {
		t.Errorf("enviados = %q", c.textos)
	}
	if err := Confirmar(c, "ana", 0); err == nil || len(c.textos) != 1 {
		t.Error("con total 0 no debía enviar nada")
	}
}
