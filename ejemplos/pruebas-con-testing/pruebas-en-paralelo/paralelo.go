package main

import (
	"fmt"
	"sync"
	"time"
)

func prueba(nombre string, wg *sync.WaitGroup) {
	time.Sleep(20 * time.Millisecond)
	wg.Done()
}

func main() {
	inicio := time.Now()
	var wg sync.WaitGroup
	wg.Add(2)
	go prueba("uno", &wg)
	go prueba("dos", &wg)
	wg.Wait()
	fmt.Println("¿menos de la suma?", time.Since(inicio) < 39*time.Millisecond)
}
