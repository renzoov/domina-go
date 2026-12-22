package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func saludar(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	_, nombre, err := c.Read(r.Context())
	if err != nil {
		return
	}
	c.Write(r.Context(), websocket.MessageText, append([]byte("hola, "), nombre...))
	c.Close(websocket.StatusGoingAway, "me voy")
}

func TestSaludar(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(saludar))
	defer s.Close()
	ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second) // nunca sin plazo
	defer cancelar()

	c, _, err := websocket.Dial(ctx, s.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	if err := c.Write(ctx, websocket.MessageText, []byte("Ana")); err != nil {
		t.Fatal(err)
	}
	if _, got, err := c.Read(ctx); err != nil || string(got) != "hola, Ana" {
		t.Errorf("recibí %q, %v", got, err)
	}
	if _, _, err := c.Read(ctx); websocket.CloseStatus(err) != websocket.StatusGoingAway {
		t.Errorf("quería el cierre 1001, y fue %v", err)
	}
}
