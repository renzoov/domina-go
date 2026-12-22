package main

import "fmt"

type Servidor struct {
	puerto int
	espera int
}

type Opcion func(*Servidor)

func ConPuerto(p int) Opcion {
	return func(s *Servidor) { s.puerto = p }
}

// Escribe aquí ConEspera

func NuevoServidor(opciones ...Opcion) *Servidor {
	s := &Servidor{puerto: 8080, espera: 30}
	for _, aplicar := range opciones {
		aplicar(s)
	}
	return s
}

func main() {
	s := NuevoServidor(ConPuerto(9000), ConEspera(5))
	fmt.Println(s.puerto, s.espera)
}
