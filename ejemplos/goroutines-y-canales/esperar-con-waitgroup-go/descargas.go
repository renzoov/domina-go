package main

import (
	"fmt"
	"sync"
)

func main() {
	urls := []string{"a.jpg", "b.jpg", "c.jpg"}
	hechas := make([]string, len(urls))
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Go(func() {
			hechas[i] = "lista " + u
		})
	}
	wg.Wait()
	for _, h := range hechas {
		fmt.Println(h)
	}
}
