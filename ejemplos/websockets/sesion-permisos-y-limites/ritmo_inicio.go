package main

import (
	"fmt"
	"time"
)

type Ritmo struct {
	fichas float64
	ultimo time.Time
}

func (r *Ritmo) Deja(ahora time.Time) bool {
	return true
}

func main() {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	r := &Ritmo{fichas: 3, ultimo: t}
	for range 4 {
		fmt.Print(r.Deja(t), " ")
	}
	fmt.Println()
	fmt.Println(r.Deja(t.Add(time.Second)), r.Deja(t.Add(time.Second)))
}
