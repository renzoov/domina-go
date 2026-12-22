package main

// Producto es una ficha del almacén.
type Producto struct {
	Nombre   string
	Precio   int // en céntimos: 450 son 4,50 €
	Unidades int
}

// Valor dice cuánto valen, en céntimos, todas sus unidades.
func (p Producto) Valor() int {
	// Paso 1: escribe aquí
	return 0
}
