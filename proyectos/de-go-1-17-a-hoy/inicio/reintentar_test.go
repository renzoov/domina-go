package main

import (
	"errors"
	"testing"
	"time"
)

func TestReintentar(t *testing.T) {
	inicio, intentos := time.Now(), 0
	err := Reintentar(5, time.Second, func() error {
		intentos++
		if intentos < 4 {
			return errors.New("todavía no")
		}
		return nil
	})
	if err != nil || intentos != 4 {
		t.Errorf("tras %d intentos dio %v", intentos, err)
	}
	// Entre 3 y 4 segundos: el reloj de verdad nunca es exacto
	if d := time.Since(inicio); d < 3*time.Second || d > 4*time.Second {
		t.Errorf("esperó %v", d)
	}
}
