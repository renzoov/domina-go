package main

import (
	"fmt"
	"sync"
	"time"
)

func fotos() { time.Sleep(time.Second) }
func mapas() { time.Sleep(2 * time.Second) }

func main() {
	var wg sync.WaitGroup
	wg.Go(fotos)
	wg.Go(mapas)
	wg.Wait()
	fmt.Println("todo listo")
}
