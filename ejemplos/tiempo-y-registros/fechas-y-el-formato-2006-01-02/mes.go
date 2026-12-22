package main

import (
	"fmt"
	"time"
)

func main() {
	f := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	texto := f.Format("2006-02-01")
	fmt.Println(texto)
	fmt.Println(f.Weekday())
}
