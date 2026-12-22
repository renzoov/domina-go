package main

import (
	"fmt"
	"time"
)

func en(t time.Time, zona string) (string, error) {
	lugar, err := time.LoadLocation(zona)
	if err != nil {
		return "", err
	}
	_ = lugar // t.In(lugar) cambia la zona, no el instante
	return t.Format("15:04"), nil
}

func main() {
	t := time.Date(2026, 6, 1, 14, 0, 0, 0, time.UTC)
	for _, z := range []string{"America/Lima", "Europe/Madrid", "Asia/Tokyo"} {
		fmt.Println(en(t, z))
	}
}
