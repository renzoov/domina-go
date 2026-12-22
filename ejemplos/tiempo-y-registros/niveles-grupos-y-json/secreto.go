package main

import (
	"log/slog"
	"os"
)

type Clave string

func (Clave) LogValue() slog.Value { return slog.StringValue("***") }

func sinHora(_ []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: sinHora}))
	log.Info("entrada", "usuario", "ana", "clave", Clave("1234"))
}
