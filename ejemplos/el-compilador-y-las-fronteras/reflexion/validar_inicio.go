package main

import "fmt"

type Cliente struct {
	Nombre string `obligatorio:"si"`
	Correo string `obligatorio:"si"`
	Nota   string
	Edad   int
}

func Validar(x any) []string {
	return nil
}

func main() {
	fmt.Println(Validar(Cliente{Nombre: "Ana"}))
	fmt.Println(Validar(struct {
		Calle string `obligatorio:"si"`
	}{}))
}
