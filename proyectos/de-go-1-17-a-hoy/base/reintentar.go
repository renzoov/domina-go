package main

import "time"

// Reintentar prueba hasta que salga bien, y espera entre un intento y otro.
func Reintentar(veces int, espera time.Duration, prueba func() error) error {
	var err error
	for i := 0; i < veces; i++ {
		if i > 0 {
			time.Sleep(espera)
		}
		if err = prueba(); err == nil {
			return nil
		}
	}
	return err
}
