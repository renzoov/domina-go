package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

func pedir(ctx context.Context) string {
	c := make(chan string, 1) // con sitio: el envío nunca se atasca
	go func() {
		time.Sleep(5 * time.Millisecond)
		c <- "tarde"
	}()
	select {
	case r := <-c:
		return r
	case <-ctx.Done():
		return "me rindo"
	}
}

func main() {
	time.Sleep(time.Millisecond)
	antes := runtime.NumGoroutine()
	ctx, cancelar := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancelar()
	fmt.Println(pedir(ctx))
	time.Sleep(20 * time.Millisecond)
	fmt.Println("atrapadas:", runtime.NumGoroutine()-antes)
}
