package main

import (
	"fmt"
	"time"
)

func main() {
	f := time.Date(2026, time.March, 9, 8, 5, 0, 0, time.UTC)
	fmt.Println(f.Format("02/01/2006 15:04"))
}
