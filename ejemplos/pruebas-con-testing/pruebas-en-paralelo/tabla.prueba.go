package main

import (
	"fmt"
	"testing"
	"time"
)

func Lenta(n int) int {
	time.Sleep(10 * time.Millisecond) // como una llamada a la red
	return n * n
}

func TestLenta(t *testing.T) {
	t.Parallel()
	for _, n := range []int{2, 3, 4} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel() // esta línea, la primera
			if got := Lenta(n); got != n*n {
				t.Errorf("Lenta(%d) = %d", n, got)
			}
		})
	}
}
