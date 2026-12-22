package main

import (
	"fmt"
	"time"
)

func main() {
	inicio := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	fin := time.Date(2026, 12, 6, 10, 30, 0, 0, time.UTC)
	fmt.Println(fin.Sub(inicio))
	fmt.Println(inicio.Add(48 * time.Hour).Format(time.DateTime))
}
