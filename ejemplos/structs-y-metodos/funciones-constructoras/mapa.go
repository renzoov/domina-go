package main

import "fmt"

type Agenda struct{ telefonos map[string]string }

func NuevaAgenda() *Agenda {
	return &Agenda{telefonos: map[string]string{}}
}

func main() {
	a := NuevaAgenda()
	a.telefonos["ana"] = "555"
	fmt.Println(len(a.telefonos))
}
