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
	if n, ok := c.datos[clave]; ok {
		n.valor = valor
		c.orden.sacar(n)
		c.orden.alFrente(n)
		return
	}
	n := &nodo[K, V]{clave: clave, valor: valor}
	c.datos[clave] = n
	c.orden.alFrente(n)
	c.recortar()
}

// Leer da el dato y lo pasa al frente. Si no está, da false.
func (c *Cache[K, V]) Leer(clave K) (V, bool) {
	n, ok := c.datos[clave]
	if !ok {
		var cero V
		return cero, false
	}
	c.orden.sacar(n)
	c.orden.alFrente(n)
	return n.valor, true
}

// recortar olvida lo más viejo mientras haya más datos que el límite.
func (c *Cache[K, V]) recortar() {
	for len(c.datos) > c.limite {
		viejo := c.orden.ultimo
		c.orden.sacar(viejo)
		delete(c.datos, viejo.clave)
	}
}

// All recorre los datos, del último que se usó al más olvidado.
func (c *Cache[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for n := c.orden.primero; n != nil; n = n.despues {
			if !yield(n.clave, n.valor) {
				return
			}
		}
	}
}
