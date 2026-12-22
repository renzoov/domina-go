package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2026, 6, 1, 14, 0, 0, 0, time.UTC)
	for _, zona := range []string{"America/Lima", "Europe/Madrid", "Asia/Tokyo"} {
		lugar, err := time.LoadLocation(zona)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(t.In(lugar).Format("15:04 -07:00"), zona)
	}
}
