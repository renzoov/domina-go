package main

import "fmt"

type Servidor struct {
	puerto   int
	registro bool
}

type Opcion func(*Servidor)

func ConPuerto(p int) Opcion {
	return func(s *Servidor) { s.puerto = p }
}

func SinRegistro() Opcion {
	return func(s *Servidor) { s.registro = false }
}

func NuevoServidor(opciones ...Opcion) *Servidor {
	s := &Servidor{puerto: 8080, registro: true}
	for _, aplicar := range opciones {
		aplicar(s)
	}
	return s
}

func main() {
	fmt.Println(*NuevoServidor())
	fmt.Println(*NuevoServidor(ConPuerto(9000)))
	fmt.Println(*NuevoServidor(ConPuerto(9000), SinRegistro()))
}
