package main

import (
	"fmt"
	"sync"
)

type Cuenta struct {
	mu    sync.Mutex // protege saldo
	saldo int
}

func (c *Cuenta) Ingresar(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.saldo += n
}

func (c *Cuenta) Saldo() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.saldo
}

func main() {
	var c Cuenta
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { c.Ingresar(10) })
	}
	wg.Wait()
	fmt.Println(c.Saldo())
}
