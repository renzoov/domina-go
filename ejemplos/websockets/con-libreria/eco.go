package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/coder/websocket"
)

func eco(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept ya contestó
	}
	defer c.CloseNow()
	for {
		tipo, texto, err := c.Read(r.Context())
		if err != nil {
			return
		}
		if err := c.Write(r.Context(), tipo, append([]byte("eco: "), texto...)); err != nil {
			return
		}
	}
}

func main() {
	s := httptest.NewServer(http.HandlerFunc(eco))
	defer s.Close()
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()

	c, _, err := websocket.Dial(ctx, s.URL, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer c.CloseNow()
	c.Write(ctx, websocket.MessageText, []byte("hola"))
	_, texto, err := c.Read(ctx)
	fmt.Println(string(texto), err)
	fmt.Println(c.Close(websocket.StatusNormalClosure, "adiós"))
}
