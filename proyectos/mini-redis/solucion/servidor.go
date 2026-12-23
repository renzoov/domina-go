package main

import (
	"bufio"
	"context"
	"errors"
	"net"
	"sync"
)

// Servir acepta conexiones y atiende cada una en su goroutine. Al cancelar ctx, deja de aceptar,
// cierra las que haya, espera a que terminen y da nil.
func Servir(ctx context.Context, l net.Listener, a *Almacen) error {
	var wg sync.WaitGroup
	defer wg.Wait()
	defer context.AfterFunc(ctx, func() { l.Close() })() // al cancelar, Accept despierta con un error
	for {
		con, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			l.Close()
			return err
		}
		wg.Go(func() {
			defer con.Close()
			defer context.AfterFunc(ctx, func() { con.Close() })()
			r, w := bufio.NewReader(con), bufio.NewWriter(con)
			for {
				orden, err := LeerOrden(r)
				if errors.Is(err, ErrProtocolo) {
					w.WriteString("-ERR " + err.Error() + "\r\n")
					w.Flush()
				}
				if err != nil {
					return
				}
				Responder(w, a, orden)
				// Si ya han llegado más órdenes, responde a todas de una vez
				if r.Buffered() == 0 && w.Flush() != nil {
					return
				}
			}
		})
	}
}
