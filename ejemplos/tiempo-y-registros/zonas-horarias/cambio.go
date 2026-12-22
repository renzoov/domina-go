package main

import (
	"fmt"
	"time"
)

func main() {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		fmt.Println(err)
		return
	}
	sabado := time.Date(2026, 3, 28, 8, 0, 0, 0, madrid)
	fmt.Println(sabado.Add(24 * time.Hour).Format("15:04"))
	fmt.Println(sabado.AddDate(0, 0, 1).Format("15:04"))
}
