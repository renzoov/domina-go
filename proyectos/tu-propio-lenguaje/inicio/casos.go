package main

// Caso es un programa y lo que debe decir, con una línea por cada «di».
type Caso struct {
	Codigo string
	Dice   string
	Falla  bool // el programa debe terminar en error
}

// Casos son las pruebas de tu lenguaje.
func Casos() []Caso {
	return []Caso{
		{Codigo: "di 1 + 1", Dice: "2"},
		// Paso 8: escribe aquí
	}
}
