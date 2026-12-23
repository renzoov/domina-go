package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	_ "net/http/pprof"
	"runtime"
	"time"
)

// Las portadas de los 200 últimos archivos
var portadas [200][]byte

// Una tienda con visitas de mentira. Cada segundo cuenta cómo está.
// Mientras corre, los perfiles están en http://localhost:6060/debug/pprof/
func main() {
	dura := flag.Duration("dura", time.Minute, "cuánto tiempo funciona")
	flag.Parse()
	go func() { log.Println(http.ListenAndServe("localhost:6060", nil)) }()

	ctx, cancelar := context.WithTimeout(context.Background(), *dura)
	defer cancelar()
	visitas := NuevasVisitas()
	precios := NuevosPrecios(func(string) int { time.Sleep(20 * time.Millisecond); return 10 })
	fuentes := []Fuente{tarda(2), tarda(5), tarda(9)}
	esperas := make(chan time.Duration, 1000)

	visita := func(i int) {
		visitas.Apuntar(fmt.Sprintf("10.%d.%d.%d", rand.N(256), rand.N(256), rand.N(256)))
		MasRapida(ctx, fuentes)
		inicio := time.Now()
		precios.Dar(fmt.Sprint("producto", i))
		select {
		case esperas <- time.Since(inicio):
		default:
		}
	}
	ventas := make([]Venta, 500)
	for i := range ventas {
		ventas[i] = Venta{fmt.Sprintf("ABC-%04d", i), i}
	}

	fmt.Println("segundo  goroutines  memoria  esperar un precio")
	reloj, segundo := time.NewTicker(10*time.Millisecond), time.NewTicker(time.Second)
	for i, s := 0, 1; ; {
		select {
		case <-ctx.Done():
			return
		case <-reloj.C:
			i++
			go visita(i)
			portadas[i%len(portadas)] = Portada(make([]byte, 256<<10))
			if i%10 == 0 {
				Informe(ventas)
			}
		case <-segundo.C:
			var m runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m)
			var peor time.Duration
			for len(esperas) > 0 {
				peor = max(peor, <-esperas)
			}
			fmt.Printf("%7d  %10d  %4d MB  %v\n", s, runtime.NumGoroutine(), m.HeapAlloc>>20, peor.Round(time.Millisecond))
			s++
		}
	}
}

func tarda(ms int) Fuente {
	return func(ctx context.Context) string {
		select {
		case <-time.After(time.Duration(ms) * time.Millisecond):
		case <-ctx.Done():
		}
		return "10 €"
	}
}
