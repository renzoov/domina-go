package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func main() {
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancelar()
	<-ctx.Done()
	fmt.Println(errors.Is(ctx.Err(), context.DeadlineExceeded))
}
