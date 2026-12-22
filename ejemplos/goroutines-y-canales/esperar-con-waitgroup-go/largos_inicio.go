package main

import (
	"fmt"
	"sync"
)

func main() {
	palabras := []string{"sol", "luna", "estrella"}
	largos := make([]int, len(palabras))
	var wg sync.WaitGroup
	for i, p := range palabras {
		// Lanza una goroutine que guarde len(p) en largos[i]
		_, _ = i, p
	}
	// Espera a todas
	_ = &wg
	fmt.Println(largos)
}
