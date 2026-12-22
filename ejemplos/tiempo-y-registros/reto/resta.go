package main

import (
	"fmt"
	"time"
)

func main() {
	a := time.Date(2026, 12, 31, 23, 50, 0, 0, time.UTC)
	b := a.Add(25 * time.Minute)
	fmt.Println(b.Format("02/01 15:04"), b.Year()-a.Year())
}
