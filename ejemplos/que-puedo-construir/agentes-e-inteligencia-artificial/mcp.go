package main

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Pregunta struct {
	Producto string `json:"producto" jsonschema:"nombre del producto"`
}
type Existencias struct {
	Cajas int `json:"cajas"`
}

func existencias(_ context.Context, _ *mcp.CallToolRequest, p Pregunta) (*mcp.CallToolResult, Existencias, error) {
	cajas, ok := map[string]int{"té": 12}[p.Producto]
	if !ok {
		return nil, Existencias{}, fmt.Errorf("no conozco %q", p.Producto)
	}
	return nil, Existencias{cajas}, nil
}

func main() {
	s := mcp.NewServer(&mcp.Implementation{Name: "almacen", Version: "v1.0.0"}, nil)
	mcp.AddTool(s, &mcp.Tool{Name: "existencias", Description: "Cuántas cajas quedan de un producto"}, existencias)

	// De verdad sería: s.Run(ctx, &mcp.StdioTransport{}). Aquí hacemos también de asistente.
	ctx := context.Background()
	aqui, alli := mcp.NewInMemoryTransports()
	if _, err := s.Connect(ctx, aqui, nil); err != nil {
		fmt.Println(err)
		return
	}
	asistente, err := mcp.NewClient(&mcp.Implementation{Name: "prueba", Version: "v1.0.0"}, nil).Connect(ctx, alli, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer asistente.Close()
	for _, p := range []string{"té", "café"} {
		r, err := asistente.CallTool(ctx, &mcp.CallToolParams{Name: "existencias", Arguments: map[string]any{"producto": p}})
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(r.IsError, r.Content[0].(*mcp.TextContent).Text)
	}
}
