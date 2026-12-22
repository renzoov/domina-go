package main

import "testing"

func Total(n, precio int) int { return n + precio } // está mal

func TestTotal(t *testing.T) {
	Total(3, 5) // la ejecuta y no comprueba nada
}
