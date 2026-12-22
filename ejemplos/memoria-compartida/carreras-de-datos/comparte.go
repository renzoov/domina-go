package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	total := 0
	for i := range 100 {
		wg.Go(func() {
			total += i
		})
	}
	wg.Wait()
	fmt.Println(total <= 4950)
}
