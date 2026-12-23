package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"net/url"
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
	inicio, err := url.Parse(flag.Arg(0))
	if err != nil || inicio.Scheme != "http" && inicio.Scheme != "https" {
		fmt.Fprintln(os.Stderr, "la dirección empieza por http:// o https://")
		os.Exit(2)
	}
	if inicio.Path == "" {
		inicio.Path = "/" // https://mi-web.com y https://mi-web.com/ son la misma página
	}
	// Ctrl+C cancela las visitas pendientes
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt)
	defer parar()

	paginas, err := Recorrer(ctx, &http.Client{Timeout: 10 * time.Second}, inicio.String(), *trabajadores)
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
