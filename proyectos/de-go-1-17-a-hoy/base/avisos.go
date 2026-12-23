package main

// Avisos prepara un aviso para cada cliente. Se envían más tarde, uno a uno.
func Avisos(clientes []string) []func() string {
	var avisos []func() string
	for _, c := range clientes {
		avisos = append(avisos, func() string { return "Hola, " + c })
	}
	return avisos
}
