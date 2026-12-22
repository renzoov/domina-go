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
		wg.Go(func() { largos[i] = len(p) })
	}
	wg.Wait()
	fmt.Println(largos)
}
