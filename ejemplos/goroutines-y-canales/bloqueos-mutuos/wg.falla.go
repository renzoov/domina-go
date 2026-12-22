package main

import (
	"fmt"
	"sync"
)

func main() {
	canal := make(chan int)
	var wg sync.WaitGroup
	wg.Go(func() { canal <- 1 })
	wg.Wait()
	fmt.Println(<-canal)
}
