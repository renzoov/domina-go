package main

import "fmt"

type Alta struct {
	Nombre string
	Edad   int
}

func (a Alta) Validar() map[string]string {
	fallos := map[string]string{}
	return fallos
}

func main() {
	fmt.Println(Alta{"Ana", 30}.Validar())
	fmt.Println(Alta{"  ", 7}.Validar())
}
