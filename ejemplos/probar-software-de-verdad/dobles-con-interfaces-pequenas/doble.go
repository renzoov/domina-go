package main

import (
	"fmt"
	"time"
)

type Reloj interface{ Ahora() time.Time }

type fijo time.Time

func (f fijo) Ahora() time.Time { return time.Time(f) }

func Saludo(r Reloj) string {
	if r.Ahora().Hour() < 12 {
		return "buenos días"
	}
	return "buenas tardes"
}

func main() {
	fmt.Println(Saludo(fijo(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))))
}
