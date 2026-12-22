package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

func corta() { time.Sleep(time.Second) }
func larga() { time.Sleep(time.Hour) }

func main() {
	var wg sync.WaitGroup
	wg.Go(corta)
	wg.Go(larga)
	time.AfterFunc(2*time.Second, func() { os.Exit(0) })
	wg.Wait()
	fmt.Println("todas")
}
