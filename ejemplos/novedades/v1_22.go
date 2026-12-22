package main

import (
	"fmt"
	"sync"
)

func main() {
	var total [3]int
	var wg sync.WaitGroup
	saluda := func(i int) { total[i] = i }
	wg.Add(3)
	//<
	for i := range 3 {
		go func() {
			defer wg.Done()
			saluda(i) // cada vuelta, su i
		}()
	}
	//>
	wg.Wait()
	fmt.Println(total)
}
