package main

import (
	"errors"
	"fmt"
	"sync"
)

func todas(tareas ...func() error) error {
	var wg sync.WaitGroup
	var primero error
	for _, t := range tareas {
		wg.Go(func() {
			if err := t(); err != nil {
				primero = err // carrera: usa sync.Once
			}
		})
	}
	return primero
}

func main() {
	bien := func() error { return nil }
	mal := func() error { return errors.New("sin red") }
	fmt.Println(todas(bien, bien))
	fmt.Println(todas(bien, mal, bien))
}
