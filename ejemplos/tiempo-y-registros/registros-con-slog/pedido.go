package main

import (
	"errors"
	"log/slog"
	"os"
)

func sinHora(_ []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey {
		return slog.Attr{} // solo aquí, para que la salida no cambie
	}
	return a
}

func main() {
	h := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{ReplaceAttr: sinHora})
	log := slog.New(h)

	log.Info("pedido recibido", "pedido", 81, "cliente", "ana")
	log.Error("no se guardó", "pedido", 81, "error", errors.New("disco lleno"))
}
