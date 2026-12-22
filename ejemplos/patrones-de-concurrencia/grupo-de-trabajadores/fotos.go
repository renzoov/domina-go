package main

import (
	"fmt"
	"sync"
)

func encoger(foto string) string { return foto + " (pequeña)" }

func main() {
	fotos := make(chan string)
	hechas := make(chan string)
	var wg sync.WaitGroup
	for range 3 { // tres trabajadores
		wg.Go(func() {
			for f := range fotos {
				hechas <- encoger(f)
			}
		})
	}
	go func() { // reparte
		for _, f := range []string{"playa", "monte", "lago", "gato"} {
			fotos <- f
		}
		close(fotos)
	}()
	go func() { wg.Wait(); close(hechas) }()

	n := 0
	for range hechas {
		n++
	}
	fmt.Println(n, "fotos")
}
