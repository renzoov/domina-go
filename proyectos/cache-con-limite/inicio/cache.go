package main

import "iter"

// Cache recuerda como mucho «limite» datos.
type Cache[K comparable, V any] struct {
	limite int
	datos  map[K]*nodo[K, V]
	orden  lista[K, V]
}

// Nueva crea una caché vacía. El límite debe ser 1 o más.
func Nueva[K comparable, V any](limite int) *Cache[K, V] {
	return &Cache[K, V]{limite: limite, datos: map[K]*nodo[K, V]{}}
}

// Poner guarda un dato, o cambia el que había, y lo deja el primero.
func (c *Cache[K, V]) Poner(clave K, valor V) {
	// Paso 3: escribe aquí
}

// Leer da el dato y lo pasa al frente. Si no está, da false.
func (c *Cache[K, V]) Leer(clave K) (V, bool) {
	// Paso 4: escribe aquí
	var cero V
	return cero, false
}

// recortar olvida lo más viejo mientras haya más datos que el límite.
func (c *Cache[K, V]) recortar() {
	// Paso 5: escribe aquí
}

// All recorre los datos, del último que se usó al más olvidado.
func (c *Cache[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		// Paso 6: escribe aquí
	}
}
