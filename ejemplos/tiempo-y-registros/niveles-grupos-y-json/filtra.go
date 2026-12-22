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
	var nivel slog.LevelVar // empieza en Info
	h := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: &nivel, ReplaceAttr: sinHora})
	log := slog.New(h)

	log.Debug("no se ve")
	nivel.Set(slog.LevelDebug)
	log.Debug("ahora sí")
}
