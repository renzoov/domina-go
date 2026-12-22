package main

import (
	"fmt"
	"time"
)

func main() {
	f, err := time.Parse("02/01/2006", "05/12/2026")
	fmt.Println(f.Format(time.DateOnly), err)
	_, err = time.Parse(time.DateOnly, "2026-02-30")
	fmt.Println(err)
}
