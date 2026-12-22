package main

import (
	"context"
	"fmt"
	"os"
	"runtime/trace"
	"time"
)

func main() {
	f, err := os.CreateTemp("", "traza")
	if err != nil {
		panic(err)
	}
	defer os.Remove(f.Name())

	trace.Start(f)
	ctx, tarea := trace.NewTask(context.Background(), "pedido")
	trace.WithRegion(ctx, "cobrar", func() { time.Sleep(5 * time.Millisecond) })
	trace.WithRegion(ctx, "enviar", func() { time.Sleep(2 * time.Millisecond) })
	tarea.End()
	trace.Stop()

	info, _ := f.Stat()
	fmt.Println("hay traza:", info.Size() > 0)
	f.Close()
}
