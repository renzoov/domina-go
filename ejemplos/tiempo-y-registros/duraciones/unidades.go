package main

import (
	"fmt"
	"time"
)

func main() {
	d := 2*time.Hour + 15*time.Minute
	fmt.Println(d)
	fmt.Println(d.Minutes())
	fmt.Println((1534 * time.Millisecond).Round(100 * time.Millisecond))
}
