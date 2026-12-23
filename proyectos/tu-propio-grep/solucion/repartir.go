package main

import "sync"

// Resultado es lo que se encontró en un archivo, o por qué no se pudo leer.
type Resultado struct {
	Ruta      string
	Hallazgos []Hallazgo
	Err       error
}

// Repartir busca en todas las rutas con varios trabajadores a la vez. Los resultados salen en el orden de las rutas.
func Repartir(rutas []string, trabajadores int, buscar func(ruta string) ([]Hallazgo, error)) []Resultado {
	resultados := make([]Resultado, len(rutas))
	turnos := make(chan int)
	var wg sync.WaitGroup
	for range trabajadores {
		wg.Go(func() {
			for i := range turnos {
				h, err := buscar(rutas[i])
				resultados[i] = Resultado{rutas[i], h, err} // cada uno escribe en su casilla
			}
		})
	}
	for i := range rutas {
		turnos <- i
	}
	close(turnos)
	wg.Wait()
	return resultados
}
