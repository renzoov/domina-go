package main

import "fmt"

type Hub struct{ clientes map[chan string]bool }

func (h *Hub) Repartir(texto string) int {
	fuera := 0
	for c := range h.clientes {
		select {
		case c <- texto:
		default:
			close(c)
			delete(h.clientes, c)
			fuera++
		}
	}
	return fuera
}

func main() {
	h := &Hub{clientes: map[chan string]bool{}}
	bien, lento := make(chan string, 9), make(chan string, 1)
	h.clientes[bien], h.clientes[lento] = true, true
	for _, m := range []string{"uno", "dos", "tres"} {
		fmt.Println(m, h.Repartir(m), len(h.clientes))
	}
	fmt.Println(len(bien))
}
