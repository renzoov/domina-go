package main

import (
	"testing"
	"testing/synctest"
	"time"
)

type Cache struct {
	valor string
	fin   time.Time
}

func (c *Cache) Poner(v string) {
	c.valor, c.fin = v, time.Now().Add(10*time.Second)
}

func (c *Cache) Leer() (string, bool) {
	if time.Now().After(c.fin) {
		return "", false
	}
	return c.valor, true
}

func TestCache(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Cache
		c.Poner("hola")
		if _, ok := c.Leer(); !ok {
			t.Error("recién puesta, debía estar")
		}
	})
}
