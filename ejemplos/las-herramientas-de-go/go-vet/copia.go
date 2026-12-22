package main

import (
	"fmt"
	"sync"
)

type Caja struct {
	mu    sync.Mutex
	total int
}

func ver(c Caja) {
	fmt.Println(c.total)
}

func main() {
	c := &Caja{total: 3}
	c.mu.Lock()
	defer c.mu.Unlock()
	fmt.Println(c.total)
}
