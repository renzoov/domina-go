package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	trabajadores := flag.Int("j", 8, "visitas a la vez")
	flag.Parse()
	if flag.NArg() != 1 || *trabajadores < 1 {
		fmt.Fprintln(os.Stderr, "uso: enlaces [-j 8] https://mi-web.com")
		os.Exit(2)
	}
	// Ctrl+C cancela las visitas pendientes
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt)
	defer parar()

	paginas, err := Recorrer(ctx, &http.Client{Timeout: 10 * time.Second}, flag.Arg(0), *trabajadores)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Print(Informe(paginas))
	for _, p := range paginas {
		if p.Rota() {
			os.Exit(1)
		}
	}
}
