package main

import (
	"fmt"
	"sync"
)

func main() {
	notas := []int{12, 18, 15}
	dobles := make([]int, len(notas))
	var wg sync.WaitGroup
	for i, n := range notas {
		wg.Go(func() { dobles[i] = n * 2 }) // cada una en su hueco
	}
	wg.Wait()
	fmt.Println(dobles)
}
