package main

import (
	"fmt"
	"time"
)

func main() {
	d, err := time.ParseDuration("1h30m")
	fmt.Println(d == 90*time.Minute, err)
	_, err = time.ParseDuration("30")
	fmt.Println(err)
}
