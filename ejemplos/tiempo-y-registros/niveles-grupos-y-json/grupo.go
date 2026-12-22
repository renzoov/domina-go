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
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: sinHora})
	log := slog.New(h)
	log.Info("petición",
		slog.Group("http", "ruta", "/pedidos", "estado", 201),
		"ms", 12,
	)
}
