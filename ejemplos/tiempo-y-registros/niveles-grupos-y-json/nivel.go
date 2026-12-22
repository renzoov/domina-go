package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
)

func main() {
	h := slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelWarn})
	ctx := context.Background()
	fmt.Println(h.Enabled(ctx, slog.LevelInfo), h.Enabled(ctx, slog.LevelError))
}
