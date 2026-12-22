package main

import (
	"context"
	"fmt"

	"github.com/coder/websocket"
)

func leer(ctx context.Context, c *websocket.Conn) error {
	_, texto, err := c.Read(context.Background())
	if err != nil {
		return err
	}
	fmt.Println(string(texto))
	return nil
}

func main() {
	fmt.Println(leer != nil)
}
