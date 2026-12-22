package main

import (
	"fmt"
	"time"
)

func main() {
	lima := time.FixedZone("Lima", -5*3600)
	a := time.Date(2026, 6, 1, 9, 0, 0, 0, lima)
	b := time.Date(2026, 6, 1, 14, 0, 0, 0, time.UTC)
	fmt.Println(a.Equal(b), a == b)
}
