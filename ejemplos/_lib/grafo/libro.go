package grafo

// Libro guarda el número de su autor; el autor se busca solo si lo piden.
type Libro struct {
	ID      string
	Titulo  string
	Precio  int
	AutorID string
}
