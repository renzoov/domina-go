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
		{Codigo: "di 5 - 3", Dice: "2"},
		{Codigo: "sea n = 1 mientras n < 3 { di n n = n + 1 }", Dice: "1\n2"},
		{Codigo: "si 1 == 2 { di 1 } sino { di 2 }", Dice: "2"},
		{Codigo: "di 7 di 1 / 0", Dice: "7", Falla: true},
	}
}
