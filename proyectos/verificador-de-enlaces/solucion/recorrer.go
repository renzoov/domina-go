package main

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
)

// Recorrer visita una web entera desde su inicio, con varios trabajadores a la vez.
// De las páginas de otras webs solo comprueba que respondan. Ninguna dirección se visita dos veces.
func Recorrer(ctx context.Context, cliente *http.Client, inicio string, trabajadores int) ([]Pagina, error) {
	origen, err := url.Parse(inicio)
	if err != nil {
		return nil, err
	}
	type turno struct{ dir, desde string }
	turnos, hechas := make(chan turno), make(chan Pagina)
	var wg sync.WaitGroup
	for range trabajadores {
		wg.Go(func() {
			for t := range turnos {
				p := Visitar(ctx, cliente, t.dir)
				p.Desde = t.desde
				hechas <- p
			}
		})
	}

	// Solo esta goroutine toca la cola y las vistas: no hace falta ningún candado
	cola, vistas, enCurso := []turno{{inicio, ""}}, map[string]bool{inicio: true}, 0
	var paginas []Pagina
	for len(cola) > 0 || enCurso > 0 {
		var salida chan<- turno // nil si no hay nada que repartir: ese caso no ocurre
		var siguiente turno
		if len(cola) > 0 {
			salida, siguiente = turnos, cola[0]
		}
		select {
		case salida <- siguiente:
			cola = cola[1:]
			enCurso++
		case p := <-hechas:
			enCurso--
			paginas = append(paginas, p)
			if ctx.Err() != nil {
				cola = nil
				continue
			}
			if u, err := url.Parse(p.URL); err != nil || u.Host != origen.Host {
				continue
			}
			for _, e := range p.Enlaces {
				if !vistas[e] {
					vistas[e] = true
					cola = append(cola, turno{e, p.URL})
				}
			}
		}
	}
	close(turnos)
	wg.Wait()
	slices.SortFunc(paginas, func(a, b Pagina) int { return cmp.Compare(a.URL, b.URL) })
	return paginas, ctx.Err()
}

// Informe escribe los enlaces rotos agrupados por la página donde están.
func Informe(paginas []Pagina) string {
	rotas := slices.DeleteFunc(slices.Clone(paginas), func(p Pagina) bool { return !p.Rota() })
	if len(rotas) == 0 {
		return fmt.Sprintf("%d direcciones y ningún enlace roto\n", len(paginas))
	}
	slices.SortStableFunc(rotas, func(a, b Pagina) int { return cmp.Compare(a.Desde, b.Desde) })
	var b strings.Builder
	for i, p := range rotas {
		if i == 0 || p.Desde != rotas[i-1].Desde {
			fmt.Fprintf(&b, "En %s\n", cmp.Or(p.Desde, "la dirección inicial"))
		}
		motivo := fmt.Sprint(p.Codigo)
		if p.Err != nil {
			motivo = "no responde"
		}
		fmt.Fprintf(&b, "  %s: %s\n", motivo, p.URL)
	}
	fmt.Fprintf(&b, "%d direcciones, %d rotas\n", len(paginas), len(rotas))
	return b.String()
}
