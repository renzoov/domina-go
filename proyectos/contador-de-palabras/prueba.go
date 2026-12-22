package main

import (
	"fmt"
	"strings"
)

// La web cambia este número por el paso en el que vas: también se repiten los anteriores.
const hasta = 6

func caso(paso int, nombre string, f func() string) {
	if paso > hasta {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("§%d|no|%s|El programa se detuvo: %v\n", paso, nombre, r)
		}
	}()
	if m := f(); m != "" {
		fmt.Printf("§%d|no|%s|%s\n", paso, nombre, strings.ReplaceAll(m, "\n", " ⏎ "))
		return
	}
	fmt.Printf("§%d|si|%s|\n", paso, nombre)
}

func igual(dio, espera any) string {
	if a, b := fmt.Sprintf("%q", dio), fmt.Sprintf("%q", espera); a == b {
		return ""
	}
	return fmt.Sprintf("Esperaba «%v» y dio «%v».", espera, dio)
}

func veces(cuenta map[string]int, palabra string, espera int) string {
	if n := cuenta[palabra]; n != espera {
		return fmt.Sprintf("Para «%s» esperaba %d y dio %d.", palabra, espera, n)
	}
	return ""
}

func main() {
	caso(1, "«Hola» queda en «hola»", func() string { return igual(Limpiar("Hola"), "hola") })
	caso(1, "«¡Árbol!» queda en «árbol»", func() string { return igual(Limpiar("¡Árbol!"), "árbol") })
	caso(1, "«1984.» queda en «1984»", func() string { return igual(Limpiar("1984."), "1984") })
	caso(1, "«físico-químico» no cambia", func() string { return igual(Limpiar("físico-químico"), "físico-químico") })

	caso(2, "«Sol, luna y SOL.» da 4 palabras", func() string {
		return igual(Palabras("Sol, luna y SOL."), []string{"sol", "luna", "y", "sol"})
	})
	caso(2, "Da igual cuántos espacios o líneas haya", func() string {
		return igual(Palabras("  uno\n\n dos\ttres "), []string{"uno", "dos", "tres"})
	})
	caso(2, "Un guion suelto no es una palabra", func() string { return igual(Palabras("mar — sal"), []string{"mar", "sal"}) })

	caso(3, "«sol» sale 2 veces y «luna», 1", func() string {
		c := Contar([]string{"sol", "luna", "sol"})
		if m := veces(c, "sol", 2); m != "" {
			return m
		}
		return veces(c, "luna", 1)
	})
	caso(3, "Hay una clave por palabra distinta", func() string {
		if n := len(Contar([]string{"a", "b", "a", "a"})); n != 2 {
			return fmt.Sprintf("Esperaba 2 claves y hay %d.", n)
		}
		return ""
	})
	caso(3, "Sin palabras, un mapa vacío y no nil", func() string {
		if c := Contar(nil); c == nil {
			return "Dio nil: crea el mapa antes de contar."
		}
		return ""
	})

	caso(4, "Borra las que sobran", func() string {
		c := map[string]int{"el": 4, "gato": 2, "la": 3}
		Quitar(c, []string{"el", "la"})
		if len(c) != 1 {
			return fmt.Sprintf("Esperaba solo «gato» y quedan %d palabras.", len(c))
		}
		return veces(c, "gato", 2)
	})
	caso(4, "Si alguna no está, no pasa nada", func() string {
		c := map[string]int{"el": 1, "gato": 2}
		Quitar(c, []string{"perro", "el"})
		if len(c) != 1 {
			return fmt.Sprintf("Esperaba solo «gato» y quedan %d palabras.", len(c))
		}
		return veces(c, "gato", 2)
	})

	caso(5, "De más a menos veces", func() string {
		return igual(Ordenar(map[string]int{"sal": 1, "mar": 5, "pez": 3}), []string{"mar", "pez", "sal"})
	})
	caso(5, "Los empates, por orden alfabético", func() string {
		// Varias veces: un mapa cambia de orden al recorrerlo
		for range 20 {
			if m := igual(Ordenar(map[string]int{"d": 2, "b": 2, "z": 9, "a": 2, "c": 2}), []string{"z", "a", "b", "c", "d"}); m != "" {
				return m
			}
		}
		return ""
	})

	const texto = "El mar y la sal. ¡El mar! Sal, mar... y pez"
	caso(6, "Dibuja las 2 primeras, sin las comunes", func() string {
		return igual(Informe(texto, 2), "mar        ███ 3\nsal        ██ 2")
	})
	caso(6, "Si pides 50 y hay 3, salen 3", func() string {
		return igual(Informe(texto, 50), "mar        ███ 3\nsal        ██ 2\npez        █ 1")
	})
	caso(6, "Un texto vacío da un informe vacío", func() string { return igual(Informe("", 5), "") })
}
