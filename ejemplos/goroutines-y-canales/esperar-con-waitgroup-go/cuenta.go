package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	notas := make([]int, 3)
	for i := range notas {
		wg.Go(func() { notas[i] = (i + 1) * 10 })
	}
	wg.Wait()
	fmt.Println(notas)
}
