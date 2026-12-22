package main

import (
	"fmt"
	"strings"
	"time"
)

// La web cambia este número por el paso en el que vas: también se repiten los anteriores.
const hasta = 6

// Tras el primer bloqueo se espera menos: así se ven todas las pruebas antes de que la web corte el programa.
var espera = time.Second

func caso(paso int, nombre string, f func() string) {
	if paso > hasta {
		return
	}
	fin := make(chan string, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fin <- fmt.Sprintf("El programa se detuvo: %v", r)
			}
		}()
		fin <- f()
	}()
	var m string
	select {
	case m = <-fin:
	case <-time.After(espera):
		m = "Se quedó esperando para siempre. ¿Falta enviar, recibir o cerrar un canal?"
		espera = 400 * time.Millisecond
	}
	if m != "" {
		fmt.Printf("§%d|no|%s|%s\n", paso, nombre, strings.ReplaceAll(m, "\n", " ⏎ "))
		return
	}
	fmt.Printf("§%d|si|%s|\n", paso, nombre)
}

func igual(dio, espera any) string {
	if a, b := fmt.Sprintf("%#v", dio), fmt.Sprintf("%#v", espera); a == b {
		return ""
	}
	return fmt.Sprintf("Esperaba «%v» y dio «%v».", espera, dio)
}

func gente(n, productos int) []Cliente {
	var cs []Cliente
	for i := range n {
		cs = append(cs, Cliente{Nombre: string(rune('a' + i%26)), Productos: productos})
	}
	return cs
}

// lleno da un canal con esos valores dentro, ya cerrado.
func lleno[T any](xs ...T) <-chan T {
	c := make(chan T, len(xs))
	for _, x := range xs {
		c <- x
	}
	close(c)
	return c
}

func nombres(cola <-chan Cliente) string {
	s := ""
	for c := range cola {
		s += c.Nombre
	}
	return s
}

func main() {
	caso(1, "Cobra a todos, en orden", func() string {
		tickets := make(chan Ticket, 9)
		Caja(1, lleno(gente(3, 1)...), tickets)
		close(tickets)
		s := ""
		for t := range tickets {
			s += t.Nombre
		}
		return igual(s, "abc")
	})
	caso(1, "El ticket lleva la caja y el cliente", func() string {
		tickets := make(chan Ticket, 1)
		ana := Cliente{"ana", 3}
		Caja(7, lleno(ana), tickets)
		if len(tickets) == 0 {
			return "No envió ningún ticket."
		}
		return igual(<-tickets, Ticket{7, ana})
	})
	caso(1, "50 productos tardan 100 ms o más", func() string {
		inicio := time.Now()
		Caja(1, lleno(Cliente{"ana", 50}), make(chan Ticket, 1))
		if t := time.Since(inicio); t < 95*time.Millisecond {
			return fmt.Sprintf("Tardó %d ms.", t.Milliseconds())
		}
		return ""
	})

	caso(2, "Salen todos, en orden, y se cierra", func() string { return igual(nombres(Cola(gente(5, 1))), "abcde") })
	caso(2, "Vuelve enseguida, aunque nadie recoja", func() string {
		if Cola(gente(5, 1)) == nil {
			return "Dio nil en vez de un canal."
		}
		return ""
	})
	caso(2, "Sin clientes, se cierra igual", func() string { return igual(nombres(Cola(nil)), "") })

	caso(3, "Sale un ticket por cliente y se cierra", func() string {
		n := 0
		for range Abrir(3, lleno(gente(9, 1)...)) {
			n++
		}
		return igual(n, 9)
	})
	caso(3, "Con 3 cajas, atienden a 3 a la vez", func() string {
		cola := make(chan Cliente)
		if Abrir(3, cola) == nil {
			return "Dio nil en vez de un canal."
		}
		limite := time.After(350 * time.Millisecond)
		for i := range 3 { // cada uno tarda 600 ms: si entran los tres, no se esperan
			select {
			case cola <- Cliente{"ana", 300}:
			case <-limite:
				return fmt.Sprintf("Solo entraron %d a la vez.", i)
			}
		}
		return ""
	})
	caso(3, "Las cajas se numeran desde 1", func() string {
		vistas := map[int]bool{}
		for t := range Abrir(1, lleno(gente(2, 1)...)) {
			vistas[t.Caja] = true
		}
		return igual(vistas, map[int]bool{1: true})
	})

	dia := func() <-chan Ticket {
		return lleno(Ticket{1, Cliente{"ana", 3}}, Ticket{2, Cliente{"leo", 5}}, Ticket{1, Cliente{"sol", 2}})
	}
	caso(4, "Cuenta 3 clientes y 10 productos", func() string {
		r := Resumir(dia())
		return igual([]int{r.Clientes, r.Productos}, []int{3, 10})
	})
	caso(4, "La caja 1 atendió a 2 y la 2, a 1", func() string { return igual(Resumir(dia()).PorCaja, map[int]int{1: 2, 2: 1}) })

	caso(5, "Si no se cierra, pasan todos en orden", func() string {
		return igual(nombres(HastaCerrar(lleno(gente(5, 1)...), nil)), "abcde")
	})
	caso(5, "Tras el cierre, deja de pasar gente", func() string {
		cierre := make(chan struct{})
		pasan := HastaCerrar(lleno(gente(500, 1)...), cierre)
		for range 3 {
			<-pasan
		}
		close(cierre)
		// Si las dos cosas están listas, select elige al azar: puede colarse alguno
		if n := len(nombres(pasan)); n > 50 {
			return fmt.Sprintf("Después del cierre pasaron %d más.", n)
		}
		return ""
	})
	caso(5, "Cierra aunque la cola esté parada", func() string {
		cierre := make(chan struct{})
		close(cierre)
		return igual(nombres(HastaCerrar(make(chan Cliente), cierre)), "")
	})
	caso(5, "Cierra aunque nadie recoja al siguiente", func() string {
		cola, cierre := make(chan Cliente), make(chan struct{})
		pasan := HastaCerrar(cola, cierre)
		cola <- Cliente{"ana", 1}
		close(cierre)
		time.Sleep(50 * time.Millisecond)
		if _, ok := <-pasan; ok {
			return "Se quedó con un cliente en la mano, sin mirar el cierre."
		}
		return ""
	})

	caso(6, "8 clientes con 3 cajas: nadie se pierde", func() string {
		r := Atender(gente(8, 2), 3, nil)
		return igual([]int{r.Clientes, r.Productos}, []int{8, 16})
	})
	caso(6, "Si se cierra pronto, no atiende a los 200", func() string {
		cierre := make(chan struct{})
		time.AfterFunc(60*time.Millisecond, func() { close(cierre) })
		if r := Atender(gente(200, 5), 2, cierre); r.Clientes == 0 || r.Clientes > 100 {
			return fmt.Sprintf("Atendió a %d.", r.Clientes)
		}
		return ""
	})
}
