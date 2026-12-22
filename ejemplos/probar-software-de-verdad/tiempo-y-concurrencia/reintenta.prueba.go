package main

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func Reintentar(veces int, espera time.Duration, f func() error) error {
	var err error
	for range veces {
		if err = f(); err == nil {
			return nil
		}
		time.Sleep(espera)
	}
	return err
}

func TestReintentar(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		inicio, llamadas := time.Now(), 0
		err := Reintentar(5, 10*time.Minute, func() error {
			llamadas++
			if llamadas < 4 {
				return errors.New("todavía no")
			}
			return nil
		})
		if err != nil || llamadas != 4 {
			t.Errorf("err = %v, llamadas = %d", err, llamadas)
		}
		if d := time.Since(inicio); d != 30*time.Minute { // exacto
			t.Errorf("tardó %v, quería 30m", d)
		}
	})
}
