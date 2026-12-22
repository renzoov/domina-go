package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Revisar func(ctx context.Context, web string) error

func Vigilar(ctx context.Context, webs []string, revisar Revisar) []string {
	return nil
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
