package main

import "errors"

var (
	ErrCantidad    = errors.New("la cantidad debe ser mayor que cero")
	ErrNoExiste    = errors.New("ese producto no existe")
	ErrSinUnidades = errors.New("no quedan tantas unidades")
)

// Almacen guarda cada producto con su nombre como clave.
type Almacen struct {
	productos map[string]*Producto
}

// Nuevo crea un almacén vacío, listo para usar.
func Nuevo() *Almacen {
	// Paso 2: escribe aquí
	return &Almacen{}
}

// Agregar mete n unidades. Si el producto ya estaba, suma y cambia el precio.
func (a *Almacen) Agregar(nombre string, precio, n int) error {
	// Paso 2: escribe aquí
	return nil
}

// Vender saca n unidades, o dice por qué no puede.
func (a *Almacen) Vender(nombre string, n int) error {
	// Paso 3: escribe aquí
	return nil
}
