package main

import (
	"fmt"
	"strings"
)

// La web cambia este número por el paso en el que vas: también se repiten los anteriores.
const hasta = 7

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

func da(n Nodo, espera float64) string {
	v, err := n.Valor()
	if err != nil {
		return "Dio un error: " + err.Error()
	}
	return igual(v, espera)
}

// lee pasa unas fichas por una parte del lector y compara el árbol que sale.
func lee(que func(*lector) (Nodo, error), espera string, fichas ...string) string {
	n, err := que(&lector{fichas: fichas})
	if err != nil {
		return "Dio un error: " + err.Error()
	}
	if n == nil {
		return "Dio nil en vez de un nodo."
	}
	return igual(Dibujar(n), espera)
}

func falla(que func(*lector) (Nodo, error), fichas ...string) string {
	if _, err := que(&lector{fichas: fichas}); err == nil {
		return "Esperaba un error y dio nil."
	}
	return ""
}

func calcula(texto string, espera float64) string {
	v, err := Calcular(texto)
	if err != nil {
		return "Dio un error: " + err.Error()
	}
	return igual(v, espera)
}

func op(izq Nodo, signo string, der Nodo) Nodo {
	return Operacion{Signo: signo, Izq: izq, Der: der}
}

func main() {
	partir := func(texto string, espera ...string) func() string {
		return func() string {
			f, err := Partir(texto)
			if err != nil {
				return "Dio un error: " + err.Error()
			}
			return igual(f, espera)
		}
	}
	caso(1, "«2 + 3» da 3 fichas", partir("2 + 3", "2", "+", "3"))
	caso(1, "«12*(3-1)», sin espacios, da 7", partir("12*(3-1)", "12", "*", "(", "3", "-", "1", ")"))
	caso(1, "«2.5» es una sola ficha", partir("2.5", "2.5"))
	caso(1, "«2 & 3» da un error", func() string {
		if _, err := Partir("2 & 3"); err == nil {
			return "Esperaba un error y dio nil."
		}
		return ""
	})

	caso(2, "2 + 3 vale 5", func() string { return da(op(Numero(2), "+", Numero(3)), 5) })
	caso(2, "10 - 4 vale 6 y 7 / 2, 3.5", func() string {
		if m := da(op(Numero(10), "-", Numero(4)), 6); m != "" {
			return m
		}
		return da(op(Numero(7), "/", Numero(2)), 3.5)
	})
	caso(2, "2 + (3 * 4) vale 14", func() string { return da(op(Numero(2), "+", op(Numero(3), "*", Numero(4))), 14) })
	caso(2, "Entre cero da ErrCero, también si está más abajo", func() string {
		cero := op(Numero(1), "/", Numero(0))
		for _, n := range []Nodo{cero, op(cero, "+", Numero(2)), op(Numero(2), "+", cero)} {
			if _, err := n.Valor(); err != ErrCero {
				return fmt.Sprintf("Esperaba ErrCero y dio «%v».", err)
			}
		}
		return ""
	})

	caso(3, "Un número se escribe tal cual", func() string {
		if m := igual(Dibujar(Numero(7)), "7"); m != "" {
			return m
		}
		return igual(Dibujar(Numero(2.5)), "2.5")
	})
	caso(3, "Una operación lleva paréntesis", func() string { return igual(Dibujar(op(Numero(2), "+", Numero(3))), "(2 + 3)") })
	caso(3, "Una dentro de otra, también", func() string {
		return igual(Dibujar(op(Numero(2), "+", op(Numero(3), "*", Numero(4)))), "(2 + (3 * 4))")
	})

	producto, suma := (*lector).producto, (*lector).suma
	caso(4, "Un número solo es un producto", func() string { return lee(producto, "7", "7") })
	caso(4, "«2 * 3» da (2 * 3)", func() string { return lee(producto, "(2 * 3)", "2", "*", "3") })
	caso(4, "«8 / 4 / 2» empieza por la izquierda", func() string { return lee(producto, "((8 / 4) / 2)", "8", "/", "4", "/", "2") })
	caso(4, "«2 *» da un error", func() string { return falla(producto, "2", "*") })

	caso(5, "«2 + 3 * 4» multiplica primero", func() string { return lee(suma, "(2 + (3 * 4))", "2", "+", "3", "*", "4") })
	caso(5, "«2 * 3 + 4», también", func() string { return lee(suma, "((2 * 3) + 4)", "2", "*", "3", "+", "4") })
	caso(5, "«10 - 4 - 3» empieza por la izquierda", func() string { return lee(suma, "((10 - 4) - 3)", "10", "-", "4", "-", "3") })
	caso(5, "«2 + * 3» da un error", func() string { return falla(suma, "2", "+", "*", "3") })

	caso(6, "«(2 + 3) * 4» suma primero", func() string { return lee(suma, "((2 + 3) * 4)", "(", "2", "+", "3", ")", "*", "4") })
	caso(6, "Funcionan unos dentro de otros", func() string {
		return lee(suma, "(2 * (3 - (1 + 1)))", "2", "*", "(", "3", "-", "(", "1", "+", "1", ")", ")")
	})
	caso(6, "Si falta cerrar, da un error", func() string { return falla(suma, "(", "2", "+", "3") })

	caso(7, "«2 + 3 * 4» da 14", func() string { return calcula("2 + 3 * 4", 14) })
	caso(7, "«(1.5 + 2.5) / 2» da 2", func() string { return calcula("(1.5 + 2.5) / 2", 2) })
	caso(7, "«1 / 0» da ErrCero", func() string {
		if _, err := Calcular("1 / 0"); err != ErrCero {
			return fmt.Sprintf("Esperaba ErrCero y dio «%v».", err)
		}
		return ""
	})
	caso(7, "«2 3», «2 )» y un texto vacío dan error", func() string {
		for _, t := range []string{"2 3", "2 )", "", "2 & 3"} {
			if _, err := Calcular(t); err == nil {
				return "Con «" + t + "» esperaba un error y dio nil."
			}
		}
		return ""
	})
}
