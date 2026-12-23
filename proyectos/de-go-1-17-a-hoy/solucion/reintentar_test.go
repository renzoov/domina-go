package main

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestReintentar(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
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
		// Dentro de la burbuja, el reloj es exacto
		if d := time.Since(inicio); d != 3*time.Second {
			t.Errorf("esperó %v", d)
		}
	})
}
