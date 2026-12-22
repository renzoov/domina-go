package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	n := 0
	for range 1000 {
		wg.Go(func() { n++ }) // carrera
	}
	wg.Wait()
	fmt.Println("¿llega a pasarse de 1000?", n > 1000)
}
