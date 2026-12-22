package main

import (
	"context"
	"errors"
	"fmt"
)

func main() {
	ctx, cancelar := context.WithCancelCause(context.Background())
	cancelar(errors.New("la persona cerró la página"))
	fmt.Println(ctx.Err())
	fmt.Println(context.Cause(ctx))
}
