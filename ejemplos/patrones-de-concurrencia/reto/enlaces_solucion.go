package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

func revisar(ctx context.Context, urls []string, n int, probar func(context.Context, string) int) ([]int, error) {
	estados := make([]int, len(urls))
	indices := make(chan int)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			for i := range indices {
				estados[i] = probar(ctx, urls[i])
			}
		})
	}
	defer wg.Wait()
	defer close(indices)
	for i := range urls {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		select {
		case indices <- i:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return estados, nil
}

func main() {
	probar := func(_ context.Context, u string) int {
		if strings.Contains(u, "roto") {
			return 404
		}
		return 200
	}
	urls := []string{"/inicio", "/roto", "/precios", "/otro-roto"}
	fmt.Println(revisar(context.Background(), urls, 2, probar))

	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	_, err := revisar(ctx, urls, 2, probar)
	fmt.Println(err)
}
