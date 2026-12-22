package main

import (
	"errors"
	"fmt"
	"testing"
	"testing/synctest"
	"time"
)

type Banco interface{ Cobrar() error }

func Vigilar(b Banco, inicio time.Time) error {
	const dia = 24 * time.Hour
	time.Sleep(time.Until(inicio.Add(30 * dia)))
	var err error
	for i := range 3 {
		if i > 0 {
			time.Sleep(dia)
		}
		if err = b.Cobrar(); err == nil {
			return nil
		}
	}
	return fmt.Errorf("tras 3 intentos: %w", err)
}

type falso struct{ fallos, llamadas int }

func (f *falso) Cobrar() error {
	f.llamadas++
	if f.llamadas <= f.fallos {
		return errors.New("tarjeta rechazada")
	}
	return nil
}

func TestVigilar(t *testing.T) {
	casos := []struct {
		fallos, llamadas, dias int
		falla                  bool
	}{{0, 1, 30, false}, {2, 3, 32, false}, {9, 3, 32, true}}
	for _, c := range casos {
		synctest.Test(t, func(t *testing.T) {
			b, inicio := &falso{fallos: c.fallos}, time.Now()
			err := Vigilar(b, inicio)
			dias := int(time.Since(inicio).Hours() / 24)
			if (err != nil) != c.falla || b.llamadas != c.llamadas || dias != c.dias {
				t.Errorf("fallos=%d: err=%v llamadas=%d días=%d; quería %d llamadas y %d días", c.fallos, err, b.llamadas, dias, c.llamadas, c.dias)
			}
		})
	}
}
