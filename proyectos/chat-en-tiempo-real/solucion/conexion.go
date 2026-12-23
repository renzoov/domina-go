package main

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// Atender une cada WebSocket con la sala. El nombre llega en la dirección: /chat?nombre=Ana.
// Si no puede entrar, responde 409 sin abrir el WebSocket.
func Atender(s *Sala) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := s.Entrar(strings.TrimSpace(r.URL.Query().Get("nombre")))
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		con, err := websocket.Accept(w, r, nil) // solo acepta páginas de este mismo servidor
		if err != nil {
			s.Salir(c)
			return
		}
		con.SetReadLimit(8 << 10)

		// Una goroutine escribe; esta lee
		var escribe sync.WaitGroup
		escribe.Go(func() {
			for m := range c.Salida {
				ctx, cancelar := context.WithTimeout(r.Context(), 5*time.Second)
				err := wsjson.Write(ctx, con, m)
				cancelar()
				if err != nil {
					break
				}
			}
			con.CloseNow() // salió de la sala o no se le puede escribir: la lectura también acaba
		})
		for {
			var m Mensaje
			if err := wsjson.Read(r.Context(), con, &m); err != nil {
				break
			}
			if m.Texto, err = Limpiar(m.Texto); err != nil {
				continue
			}
			m.De = c.Nombre // nunca el que diga el mensaje
			s.Difundir(m)
		}
		s.Salir(c) // cierra Salida y así termina la que escribe
		escribe.Wait()
	})
}
