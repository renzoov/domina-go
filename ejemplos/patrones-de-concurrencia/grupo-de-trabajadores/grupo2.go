package main

import (
	"fmt"
	"sync"
)

func main() {
	fotos, hechas := make(chan int), make(chan int, 3)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for f := range fotos {
				hechas <- f * 10
			}
		})
	}
	for f := range 3 {
		fotos <- f
	}
	close(fotos)
	wg.Wait()
	fmt.Println(len(hechas), "hechas")
}
