package main

import (
	"fmt"
	"time"
)

func main() {
	f := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	fmt.Println(f.AddDate(0, 0, 7).Format(time.DateOnly))
	fmt.Println(f.AddDate(0, 1, 0).Format(time.DateOnly))
	fmt.Println(f.Before(f.AddDate(0, 0, 1)))
}
