package main

import (
	"fmt"
	"strings"
)

type Consulta struct {
	tabla  string
	partes []string
	datos  []any
	orden  string
}

func De(tabla string) *Consulta { return &Consulta{tabla: tabla} }

func (c *Consulta) Donde(condicion string, dato any) *Consulta {
	c.partes = append(c.partes, condicion)
	c.datos = append(c.datos, dato)
	return c
}

func (c *Consulta) Orden(columna string) *Consulta {
	c.orden = columna
	return c
}

func (c *Consulta) SQL() (string, []any) {
	s := "SELECT * FROM " + c.tabla
	if len(c.partes) > 0 {
		s += " WHERE " + strings.Join(c.partes, " AND ")
	}
	if c.orden != "" {
		s += " ORDER BY " + c.orden
	}
	return s, c.datos
}

func main() {
	fmt.Println(De("productos").SQL())
	fmt.Println(De("productos").Donde("precio <= ?", 300).Donde("nombre <> ?", "sal").Orden("precio").SQL())
}
