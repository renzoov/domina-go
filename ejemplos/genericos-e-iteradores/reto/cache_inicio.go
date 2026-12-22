package main

import (
	"fmt"
	"iter"
)

type Cache[K comparable, V any] struct {
	datos    map[K]V
	orden    []K
	calcular func(K) V
}

func NuevaCache[K comparable, V any](f func(K) V) *Cache[K, V] {
	return &Cache[K, V]{datos: map[K]V{}, calcular: f}
}

func (c *Cache[K, V]) Pedir(k K) V {
	return c.calcular(k)
}

func (c *Cache[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
	}
}

func main() {
	veces := 0
	c := NuevaCache(func(s string) int { veces++; return len(s) })

	fmt.Println(c.Pedir("luna"), c.Pedir("sol"), c.Pedir("luna"))
	fmt.Println("calculado", veces, "veces")
	for k, v := range c.All() {
		fmt.Println(k, v)
	}
}
