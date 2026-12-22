package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

var ErrStock = errors.New("no hay suficiente")

type Almacen struct {
	mu    sync.Mutex
	stock map[string]int
}

func (a *Almacen) Vender(pedido map[string]int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	for p, n := range pedido {
		if a.stock[p] < n {
			return fmt.Errorf("%s: %w", p, ErrStock)
		}
	}
	for p, n := range pedido {
		a.stock[p] -= n
	}
	return nil
}

func main() {
	a := &Almacen{stock: map[string]int{"pan": 5, "té": 1}}
	fmt.Println(a.Vender(map[string]int{"pan": 2, "té": 3}))
	fmt.Println(a.stock)

	var wg sync.WaitGroup
	var vendidos atomic.Int32
	for range 20 {
		wg.Go(func() {
			if a.Vender(map[string]int{"pan": 1}) == nil {
				vendidos.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println(vendidos.Load(), a.stock)
}
