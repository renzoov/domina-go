package main

import (
	"fmt"
	"time"
)

func main() {
	f := time.Date(2026, time.December, 5, 18, 30, 0, 0, time.UTC)
	fmt.Println(f.Format("2006-01-02"))
	fmt.Println(f.Format("02/01/06 3:04 PM"))
	fmt.Println(f.Format(time.RFC3339))
}
