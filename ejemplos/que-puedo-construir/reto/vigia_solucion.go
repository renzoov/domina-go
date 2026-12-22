package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

type Revisar func(ctx context.Context, web string) error

func Vigilar(ctx context.Context, webs []string, revisar Revisar) []string {
	var (
		mu     sync.Mutex
		wg     sync.WaitGroup
		fallos []string
	)
	for _, web := range webs {
		wg.Go(func() {
			ctx, cancelar := context.WithTimeout(ctx, 50*time.Millisecond)
			defer cancelar()
			if err := revisar(ctx, web); err != nil {
				mu.Lock()
				defer mu.Unlock()
				fallos = append(fallos, fmt.Sprintf("%s: %v", web, err))
			}
		})
	}
	wg.Wait()
	slices.Sort(fallos)
	return fallos
}

func main() {
	revisar := func(ctx context.Context, web string) error {
		switch web {
		case "caida":
			return errors.New("contestó 503")
		case "lenta":
			<-ctx.Done() // no contesta nunca
			return ctx.Err()
		}
		return nil
	}
	inicio := time.Now()
	for _, f := range Vigilar(context.Background(), []string{"tienda", "lenta", "blog", "caida"}, revisar) {
		fmt.Println(f)
	}
	fmt.Println("¿a tiempo?", time.Since(inicio) < time.Second)
}
