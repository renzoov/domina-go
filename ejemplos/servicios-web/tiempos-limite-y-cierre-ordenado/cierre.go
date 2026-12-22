package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	empezo := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(empezo)
		time.Sleep(30 * time.Millisecond) // trabajo a medias
		fmt.Fprint(w, "pedido guardado")
	}))
	respuesta := make(chan string)
	go func() {
		resp, err := http.Get(srv.URL)
		if err != nil {
			respuesta <- err.Error()
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		respuesta <- string(b)
	}()

	<-empezo
	go srv.Config.Shutdown(context.Background()) // pedimos cerrar a mitad
	fmt.Println(<-respuesta)
}
