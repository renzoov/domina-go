package main

import "fmt"

// buscar hace de base de datos lenta: es lo que la caché te ahorra.
func buscar(nombre string) string {
	fmt.Println("  buscando a", nombre, "en la base de datos…")
	return "perfil de " + nombre
}

func main() {
	cache := Nueva[string, string](3)

	for _, nombre := range []string{"ana", "leo", "sol", "ana", "mar", "leo"} {
		if perfil, ok := cache.Leer(nombre); ok {
			fmt.Println(perfil, "(de la caché)")
			continue
		}
		perfil := buscar(nombre)
		cache.Poner(nombre, perfil)
		fmt.Println(perfil)
	}

	fmt.Println("Quedan, del más reciente al más viejo:")
	for nombre := range cache.All() {
		fmt.Println("-", nombre)
	}
}
