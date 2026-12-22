package main

import "fmt"

type Cliente struct {
	Nombre  string
	Compras int
}

// Pura: mismos datos, mismo resultado.
func premiados(cs []Cliente, minimo int) []string {
	var r []string
	for _, c := range cs {
		if c.Compras >= minimo {
			r = append(r, c.Nombre)
		}
	}
	return r
}

// La orilla: lee, llama y escribe. Casi nada que probar.
func Premiar(leer func() ([]Cliente, error), enviar func(string) error) error {
	cs, err := leer()
	if err != nil {
		return err
	}
	for _, n := range premiados(cs, 10) {
		if err := enviar(n); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	leer := func() ([]Cliente, error) { return []Cliente{{"ana", 12}, {"beto", 3}}, nil }
	enviar := func(n string) error { fmt.Println("premio para", n); return nil }
	fmt.Println(Premiar(leer, enviar))
}
