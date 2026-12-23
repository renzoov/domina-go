package main

import "bytes"

// Portada da los 64 primeros bytes de un archivo: con eso basta para saber de qué tipo es.
func Portada(archivo []byte) []byte {
	// Un trozo de un slice mantiene vivo el slice entero: hay que copiarlo
	return bytes.Clone(archivo[:min(64, len(archivo))])
}
