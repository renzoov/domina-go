package main

import (
	"context"
	"fmt"
	"time"
)

func conPlazo(max time.Duration, f func() string) (string, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), max)
	defer cancelar()
	r := make(chan string, 1)
	go func() { r <- f() }()
	select {
	case s := <-r:
		return s, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	fmt.Println(conPlazo(time.Second, func() string { return "a tiempo" }))
	_, err := conPlazo(10*time.Millisecond, func() string { time.Sleep(300 * time.Millisecond); return "tarde" })
	fmt.Println(err)
}
