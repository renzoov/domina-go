package main

import (
	"log/slog"
	"os"
)

func sinHora(_ []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

func main() {
	h := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: sinHora})
	log := slog.New(h).With("pedido", 81)
	log.Info("validado")
	log.Info("cobrado", "monto", 30)
}
