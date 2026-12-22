package main

import (
	"fmt"
	"time"
)

func faltan(hoy, fin string) (int, error) {
	a, err := time.Parse(time.DateOnly, hoy)
	if err != nil {
		return 0, err
	}
	// Lee también fin y resta: b.Sub(a).Hours() / 24
	_ = a
	return 0, nil
}

func main() {
	fmt.Println(faltan("2026-12-22", "2027-01-01"))
	_, err := faltan("22/12/2026", "2027-01-01")
	fmt.Println(err != nil)
}
