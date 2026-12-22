package main

import (
	"fmt"
	"sync"
)

type Caja struct {
	mu    sync.Mutex
	total int
}

func (c *Caja) Total() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.total
}

func (c *Caja) Sumar(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total += n
	fmt.Println(c.Total())
}

func main() {
	var c Caja
	c.Sumar(5)
}
