package main

// Resultado es lo que se encontró en un archivo, o por qué no se pudo leer.
type Resultado struct {
	Ruta      string
	Hallazgos []Hallazgo
	Err       error
}

// Repartir busca en todas las rutas con varios trabajadores a la vez. Los resultados salen en el orden de las rutas.
func Repartir(rutas []string, trabajadores int, buscar func(ruta string) ([]Hallazgo, error)) []Resultado {
	// Paso 4: escribe aquí
	return nil
}
