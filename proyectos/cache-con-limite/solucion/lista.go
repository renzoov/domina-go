package main

// nodo guarda un dato y sabe quién va antes y quién después.
type nodo[K comparable, V any] struct {
	clave          K
	valor          V
	antes, despues *nodo[K, V]
}

// lista tiene delante lo último que se usó y detrás lo más olvidado.
type lista[K comparable, V any] struct {
	primero, ultimo *nodo[K, V]
}

// alFrente pone un nodo suelto el primero.
func (l *lista[K, V]) alFrente(n *nodo[K, V]) {
	n.despues = l.primero
	if l.primero != nil {
		l.primero.antes = n
	} else {
		l.ultimo = n
	}
	l.primero = n
}

// sacar quita un nodo de la lista y une a sus vecinos.
func (l *lista[K, V]) sacar(n *nodo[K, V]) {
	if n.antes != nil {
		n.antes.despues = n.despues
	} else {
		l.primero = n.despues
	}
	if n.despues != nil {
		n.despues.antes = n.antes
	} else {
		l.ultimo = n.antes
	}
	n.antes, n.despues = nil, nil
}
