package main

import (
	"errors"
	"fmt"
	"time"
)

var ErrTarde = errors.New("sin respuesta")

func pedir(tarda time.Duration) (string, error) {
	c := make(chan string, 1)
	go func() {
		time.Sleep(tarda)
		c <- "datos"
	}()
	select {
	case r := <-c:
		return r, nil
	case <-time.After(100 * time.Millisecond):
		return "", ErrTarde
	}
}

func main() {
	fmt.Println(pedir(10 * time.Millisecond))
	fmt.Println(pedir(2 * time.Second))
}
