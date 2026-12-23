package main

import (
	"fmt"
	"strings"
)

// La web cambia este número por el paso en el que vas: también se repiten los anteriores.
const hasta = 8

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

// partido escribe las fichas separadas por espacios, sin la última.
func partido(codigo string) string {
	fs, err := Partir(codigo)
	if err != nil {
		return "error: " + err.Error()
	}
	var ts []string
	for _, f := range fs {
		if f.Tipo != Fin {
			ts = append(ts, f.Texto)
		}
	}
	return strings.Join(ts, " ")
}

// aFichas parte por espacios, para probar el lector sin depender de Partir.
func aFichas(t string) *lector {
	var fs []Ficha
	for _, x := range strings.Fields(t) {
		tipo := Signo
		if x[0] >= '0' && x[0] <= '9' {
			tipo = Numero
		} else if x[0] >= 'a' && x[0] <= 'z' {
			tipo = Nombre
		}
		fs = append(fs, Ficha{tipo, x, 1})
	}
	return &lector{fichas: append(fs, Ficha{Fin, "", 1})}
}

func dibuja(x Expresion) string {
	switch x := x.(type) {
	case Literal:
		return fmt.Sprint(x.Valor)
	case Variable:
		return x.Nombre
	case Binaria:
		return "(" + dibuja(x.Izq) + " " + x.Signo + " " + dibuja(x.Der) + ")"
	}
	return "?"
}

func lee(t, espera string) string {
	x, err := aFichas(t).expresion(0)
	if err != nil {
		return "Dio un error: " + err.Error()
	}
	return igual(dibuja(x), espera)
}

func evalua(x Expresion, e Entorno, espera Valor) string {
	v, err := x.Evaluar(e)
	if err != nil {
		return "Dio un error: " + err.Error()
	}
	if v != espera {
		return fmt.Sprintf("Esperaba «%v» y dio «%v».", espera, v)
	}
	return ""
}

// conLinea comprueba que hay un error y que dice esa línea.
func conLinea(err error, n int) string {
	if err == nil {
		return "Esperaba un error y dio nil."
	}
	if !strings.Contains(err.Error(), fmt.Sprintf("línea %d", n)) {
		return fmt.Sprintf("El error no dice «línea %d»: %v", n, err)
	}
	return ""
}

func ejecuta(s Sentencia, e Entorno, espera ...string) string {
	p := &Programa{Variables: e}
	if err := s.Ejecutar(p); err != nil {
		return "Dio un error: " + err.Error()
	}
	return igual(p.Dicho, espera)
}

func corre(codigo string, espera ...string) string {
	d, err := Correr(codigo)
	if err != nil {
		return "Dio un error: " + err.Error()
	}
	return igual(d, espera)
}

// malos cuenta los casos que no salen como dicen.
func malos(cs []Caso) (n int, primero string) {
	for _, c := range cs {
		d, err := Correr(c.Codigo)
		if dice := strings.Join(d, "\n"); dice != c.Dice || (err != nil) != c.Falla {
			if n++; n == 1 {
				primero = fmt.Sprintf("«%s» dijo «%s», error: %v.", c.Codigo, dice, err)
			}
		}
	}
	return n, primero
}

// descubre estropea un signo y mira si algún caso lo nota.
func descubre(signo, por string) string {
	if n, _ := malos(Casos()); n > 0 {
		return "Arregla antes los casos que fallan."
	}
	bueno := operar
	defer func() { operar = bueno }()
	vueltas := 0
	operar = func(s string, a, b Valor) (Valor, error) {
		// Con el signo cambiado, un bucle puede no acabar nunca
		if vueltas++; vueltas > 20000 {
			return nil, fmt.Errorf("no termina")
		}
		if s == signo {
			s = por
		}
		return bueno(s, a, b)
	}
	if n, _ := malos(Casos()); n == 0 {
		return "Cambié «" + signo + "» por «" + por + "» en tu lenguaje y ningún caso se dio cuenta."
	}
	return ""
}

func main() {
	uno, dos := Literal{1}, Literal{2}
	n := Variable{"n", 4}

	caso(1, "«sea x = 6» da 4 fichas", func() string { return igual(partido("sea x = 6"), "sea x = 6") })
	caso(1, "«x<=10» y «a==b»: signos de dos letras", func() string { return igual(partido("x<=10 a==b"), "x <= 10 a == b") })
	caso(1, "Un texto con espacios es una sola ficha", func() string {
		fs, err := Partir(`di "hola, Go"`)
		if err != nil || len(fs) != 3 {
			return fmt.Sprintf("Esperaba 3 fichas, contando la de fin, y dio %d. Error: %v.", len(fs), err)
		}
		return igual(fs[1], Ficha{Texto, "hola, Go", 1})
	})
	caso(1, "Cada ficha sabe su línea", func() string {
		fs, err := Partir("di 1\n\ndi 2")
		if err != nil || len(fs) != 5 {
			return fmt.Sprintf("Esperaba 5 fichas, contando la de fin, y dio %d. Error: %v.", len(fs), err)
		}
		return igual([]int{fs[0].Linea, fs[2].Linea, fs[4].Linea}, []int{1, 3, 3})
	})
	caso(1, "Un signo raro y unas comillas sin cerrar dan error", func() string {
		for _, t := range []string{"di 1\ndi 2 & 3", "di 1\ndi \"hola"} {
			_, err := Partir(t)
			if m := conLinea(err, 2); m != "" {
				return m
			}
		}
		return ""
	})

	caso(2, "Una variable da su valor", func() string { return evalua(n, Entorno{"n": 7}, 7) })
	caso(2, "Si no existe, el error dice la línea", func() string {
		_, err := n.Evaluar(Entorno{})
		return conLinea(err, 4)
	})
	caso(2, "n * 2 + 1 vale 15", func() string {
		return evalua(Binaria{"+", Binaria{"*", n, dos, 1}, uno, 1}, Entorno{"n": 7}, 15)
	})
	caso(2, "Un fallo al operar también dice la línea", func() string {
		_, err := Binaria{"/", uno, Literal{0}, 6}.Evaluar(Entorno{})
		return conLinea(err, 6)
	})

	caso(3, "«2 + 3 * 4» multiplica primero", func() string { return lee("2 + 3 * 4", "(2 + (3 * 4))") })
	caso(3, "«9 - 3 - 2» empieza por la izquierda", func() string { return lee("9 - 3 - 2", "((9 - 3) - 2)") })
	caso(3, "«a + 1 < b * 2» compara al final", func() string { return lee("a + 1 < b * 2", "((a + 1) < (b * 2))") })
	caso(3, "«( 2 + 3 ) * 4» respeta los paréntesis", func() string { return lee("( 2 + 3 ) * 4", "((2 + 3) * 4)") })
	caso(3, "«2 +» da un error", func() string {
		_, err := aFichas("2 +").expresion(0)
		return conLinea(err, 1)
	})

	menor := Binaria{"<", n, Literal{3}, 1}
	si := Si{menor, []Sentencia{Di{uno}}, []Sentencia{Di{dos}}}
	mas := Asigna{"n", Binaria{"+", n, uno, 1}, false, 1}
	caso(4, "Si elige un camino u otro", func() string {
		if m := ejecuta(si, Entorno{"n": 0}, "1"); m != "" {
			return m
		}
		return ejecuta(si, Entorno{"n": 5}, "2")
	})
	caso(4, "Mientras repite 3 veces", func() string {
		return ejecuta(Mientras{menor, []Sentencia{Di{n}, mas}}, Entorno{"n": 0}, "0", "1", "2")
	})
	caso(4, "Mientras puede no entrar nunca", func() string {
		return ejecuta(Mientras{menor, []Sentencia{Di{n}}}, Entorno{"n": 9})
	})
	caso(4, "Un error dentro lo para todo", func() string {
		for _, s := range []Sentencia{Mientras{menor, []Sentencia{Di{Variable{"z", 8}}}}, Si{menor, []Sentencia{Di{Variable{"z", 8}}}, nil}} {
			if m := conLinea(s.Ejecutar(&Programa{Variables: Entorno{"n": 0}}), 8); m != "" {
				return m
			}
		}
		return ""
	})

	caso(5, "Lee las 3 sentencias del bloque", func() string {
		b, err := aFichas("{ sea x = 1 di x x = 2 }").bloque()
		if err != nil {
			return "Dio un error: " + err.Error()
		}
		return igual(len(b), 3)
	})
	caso(5, "Se queda justo detrás de la llave", func() string {
		l := aFichas("{ di 1 } di 2")
		if _, err := l.bloque(); err != nil {
			return "Dio un error: " + err.Error()
		}
		return igual(l.mira().Texto, "di")
	})
	caso(5, "Si falta una llave, da un error", func() string {
		for _, t := range []string{"di 1 }", "{ di 1"} {
			if _, err := aFichas(t).bloque(); err == nil {
				return "Con «" + t + "» esperaba un error y dio nil."
			}
		}
		return ""
	})

	sentencia := func(t string, e Entorno, espera ...string) func() string {
		return func() string {
			s, err := aFichas(t).sentencia()
			if err != nil {
				return "Dio un error: " + err.Error()
			}
			return ejecuta(s, e, espera...)
		}
	}
	caso(6, "Lee un «mientras»", sentencia("mientras n < 2 { di n n = n + 1 }", Entorno{"n": 0}, "0", "1"))
	caso(6, "Lee un «si» con su «sino»", sentencia("si n < 2 { di 1 } sino { di 2 }", Entorno{"n": 5}, "2"))
	caso(6, "El «sino» no es obligatorio", func() string {
		l := aFichas("si n < 2 { di 1 } di 3")
		if _, err := l.sentencia(); err != nil {
			return "Dio un error: " + err.Error()
		}
		return igual(l.mira().Texto, "di")
	})
	caso(6, "Uno dentro de otro", sentencia("mientras n < 3 { si n == 1 { di 7 } n = n + 1 }", Entorno{"n": 0}, "7"))

	caso(7, "Ejecuta el programa de la tarjeta: 42", func() string { return corre("sea x = 6\nsea y = 7\ndi x * y", "42") })
	caso(7, "Suma del 1 al 10: 55", func() string {
		return corre("sea s = 0\nsea i = 1\nmientras i <= 10 {\n  s = s + i\n  i = i + 1\n}\ndi s", "55")
	})
	caso(7, "Si falla, guarda lo ya dicho", func() string {
		d, err := Correr("di 1\ndi z")
		if m := conLinea(err, 2); m != "" {
			return m
		}
		return igual(d, []string{"1"})
	})
	caso(7, "Un programa mal escrito no dice nada", func() string {
		d, err := Correr("di 1\nsi 1 {")
		if err == nil || len(d) > 0 {
			return fmt.Sprintf("Esperaba solo un error, y dijo %v. Error: %v.", d, err)
		}
		return ""
	})

	caso(8, "Hay 5 casos o más, y todos pasan", func() string {
		if k := len(Casos()); k < 5 {
			return fmt.Sprintf("Hay %d.", k)
		}
		if k, primero := malos(Casos()); k > 0 {
			return fmt.Sprintf("Fallan %d. El primero: %s", k, primero)
		}
		return ""
	})
	caso(8, "Descubren una resta que suma", func() string { return descubre("-", "+") })
	caso(8, "Descubren un «<» que hace de «<=»", func() string { return descubre("<", "<=") })
	caso(8, "Alguno comprueba un error", func() string {
		for _, c := range Casos() {
			if c.Falla {
				return ""
			}
		}
		return "Ninguno tiene Falla: true."
	})
}
