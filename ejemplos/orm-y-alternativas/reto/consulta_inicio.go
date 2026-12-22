package main

import "fmt"

type Consulta struct {
	tabla  string
	partes []string
	datos  []any
	orden  string
}

func De(tabla string) *Consulta { return &Consulta{tabla: tabla} }

func (c *Consulta) Donde(condicion string, dato any) *Consulta {
	return c
}

func (c *Consulta) Orden(columna string) *Consulta {
	return c
}

func (c *Consulta) SQL() (string, []any) {
	return "SELECT * FROM " + c.tabla, c.datos
}

func main() {
	fmt.Println(De("productos").SQL())
	fmt.Println(De("productos").Donde("precio <= ?", 300).Donde("nombre <> ?", "sal").Orden("precio").SQL())
}
