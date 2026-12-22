package main

import (
	"context"
	"fmt"
	"time"
)

func precio(ctx context.Context, tarda time.Duration) (int, error) {
	select {
	case <-time.After(tarda): // hace de API ajena
		return 30, nil
	case <-ctx.Done():
		return 0, fmt.Errorf("pedir precio: %w", ctx.Err())
	}
}

func main() {
	ctx, cancelar := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelar()
	fmt.Println(precio(ctx, time.Millisecond))
	fmt.Println(precio(ctx, time.Minute))
}
