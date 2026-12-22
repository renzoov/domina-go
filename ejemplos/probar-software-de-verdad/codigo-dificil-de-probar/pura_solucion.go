package main

import (
	"fmt"
	"time"
)

type Factura struct {
	Vence   time.Time
	Avisada bool
}

func toca(f Factura, hoy time.Time) bool {
	return !f.Avisada && !f.Vence.After(hoy.AddDate(0, 0, 3))
}

func main() {
	hoy := time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC)
	en := func(dias int) time.Time { return hoy.AddDate(0, 0, dias) }
	fmt.Println(toca(Factura{en(3), false}, hoy), toca(Factura{en(4), false}, hoy))
	fmt.Println(toca(Factura{en(1), true}, hoy))
}
