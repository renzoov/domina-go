package main

// Portada da los 64 primeros bytes de un archivo: con eso basta para saber de qué tipo es.
func Portada(archivo []byte) []byte {
	return archivo[:min(64, len(archivo))]
}
