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

// recorre lee la lista en los dos sentidos y comprueba que coinciden.
func recorre(l *lista[string, int], espera ...string) string {
	var ida, vuelta []string
	for n := l.primero; n != nil; n = n.despues {
		if ida = append(ida, n.clave); len(ida) > 20 {
			return "La lista da vueltas: un «despues» apunta hacia atrás."
		}
	}
	for n := l.ultimo; n != nil; n = n.antes {
		if vuelta = append([]string{n.clave}, vuelta...); len(vuelta) > 20 {
			return "La lista da vueltas: un «antes» apunta hacia delante."
		}
	}
	if m := igual(ida, espera); m != "" {
		return "Desde el primero: " + m
	}
	if m := igual(vuelta, espera); m != "" {
		return "Desde el último: " + m
	}
	return ""
}

func suelto(clave string) *nodo[string, int] { return &nodo[string, int]{clave: clave} }

// monta une nodos a mano, sin usar alFrente.
func monta(claves ...string) (*lista[string, int], []*nodo[string, int]) {
	l := &lista[string, int]{}
	var ns []*nodo[string, int]
	for _, c := range claves {
		n := suelto(c)
		if n.antes = l.ultimo; l.ultimo == nil {
			l.primero = n
		} else {
			l.ultimo.despues = n
		}
		l.ultimo = n
		ns = append(ns, n)
	}
	return l, ns
}

func llena(limite int, claves ...string) *Cache[string, int] {
	c := Nueva[string, int](limite)
	for i, k := range claves {
		c.Poner(k, i+1)
	}
	return c
}

func leyo(c *Cache[string, int], clave string, espera int) string {
	v, ok := c.Leer(clave)
	if !ok {
		return "No encontró «" + clave + "»."
	}
	return igual(v, espera)
}

func main() {
	caso(1, "En una lista vacía, es el primero y el último", func() string {
		l := &lista[string, int]{}
		l.alFrente(suelto("ana"))
		return recorre(l, "ana")
	})
	caso(1, "El nuevo va delante de los demás", func() string {
		l := &lista[string, int]{}
		for _, k := range []string{"ana", "leo", "sol"} {
			l.alFrente(suelto(k))
		}
		return recorre(l, "sol", "leo", "ana")
	})

	quita := func(i int, espera ...string) func() string {
		return func() string {
			l, ns := monta("ana", "leo", "sol")
			l.sacar(ns[i])
			return recorre(l, espera...)
		}
	}
	caso(2, "Saca el de en medio", quita(1, "ana", "sol"))
	caso(2, "Saca el primero", quita(0, "leo", "sol"))
	caso(2, "Saca el último", quita(2, "ana", "leo"))
	caso(2, "Saca el único que hay", func() string {
		l, ns := monta("ana")
		l.sacar(ns[0])
		return recorre(l)
	})
	caso(2, "El que sale no apunta a nadie", func() string {
		l, ns := monta("ana", "leo", "sol")
		l.sacar(ns[1])
		if ns[1].antes != nil || ns[1].despues != nil {
			return "Sigue apuntando a un vecino: pon sus dos punteros a nil."
		}
		return ""
	})

	caso(3, "Lo nuevo queda el primero", func() string {
		c := llena(9, "ana", "leo", "sol")
		if len(c.datos) != 3 {
			return fmt.Sprintf("Esperaba 3 datos en el mapa y hay %d.", len(c.datos))
		}
		return recorre(&c.orden, "sol", "leo", "ana")
	})
	caso(3, "Repetir una clave cambia su valor y la adelanta", func() string {
		c := llena(9, "ana", "leo", "ana")
		if m := recorre(&c.orden, "ana", "leo"); m != "" {
			return m
		}
		return igual(c.datos["ana"].valor, 3)
	})

	caso(4, "Da el valor y true", func() string { return leyo(llena(9, "ana", "leo"), "ana", 1) })
	caso(4, "Lo que lees pasa al frente", func() string {
		c := llena(9, "ana", "leo", "sol")
		c.Leer("ana")
		return recorre(&c.orden, "ana", "sol", "leo")
	})
	caso(4, "Si no está, da 0 y false", func() string {
		if v, ok := llena(9, "ana").Leer("mar"); ok || v != 0 {
			return fmt.Sprintf("Esperaba 0 y false, y dio %v y %v.", v, ok)
		}
		return ""
	})

	caso(5, "Con límite 2, olvida el más viejo", func() string {
		c := llena(2, "ana", "leo", "sol")
		if m := recorre(&c.orden, "sol", "leo"); m != "" {
			return m
		}
		if _, sigue := c.datos["ana"]; sigue {
			return "«ana» salió de la lista, pero sigue en el mapa."
		}
		return ""
	})
	caso(5, "Leer salva del olvido", func() string {
		c := llena(2, "ana", "leo")
		c.Leer("ana")
		c.Poner("sol", 3)
		return recorre(&c.orden, "sol", "ana")
	})
	caso(5, "Con límite 1 también funciona", func() string { return recorre(&llena(1, "ana", "leo", "sol").orden, "sol") })
	caso(5, "Tras 1000 datos, sigue habiendo 3", func() string {
		c := Nueva[string, int](3)
		for i := range 1000 {
			c.Poner(fmt.Sprint(i), i)
		}
		if len(c.datos) != 3 {
			return fmt.Sprintf("Hay %d.", len(c.datos))
		}
		return recorre(&c.orden, "999", "998", "997")
	})

	caso(6, "Del más reciente al más viejo", func() string {
		var ks []string
		var vs []int
		for k, v := range llena(9, "ana", "leo", "sol").All() {
			ks, vs = append(ks, k), append(vs, v)
		}
		if m := igual(ks, []string{"sol", "leo", "ana"}); m != "" {
			return m
		}
		return igual(vs, []int{3, 2, 1})
	})
	caso(6, "Se puede parar con break", func() string {
		vueltas := 0
		for range llena(9, "ana", "leo", "sol").All() {
			vueltas++
			break
		}
		return igual(vueltas, 1)
	})
	caso(6, "Recorrer no cambia el orden", func() string {
		c := llena(9, "ana", "leo")
		vueltas := 0
		for range c.All() {
			vueltas++
		}
		if vueltas != 2 {
			return fmt.Sprintf("Esperaba 2 vueltas y dio %d.", vueltas)
		}
		return recorre(&c.orden, "leo", "ana")
	})
}
