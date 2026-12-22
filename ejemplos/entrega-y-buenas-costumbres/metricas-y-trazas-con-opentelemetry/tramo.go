package main

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func main() {
	memoria := tracetest.NewInMemoryExporter() // en producción, tu herramienta
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(memoria))
	tracer := tp.Tracer("tienda")

	ctx, compra := tracer.Start(context.Background(), "comprar")
	_, cobro := tracer.Start(ctx, "cobrar") // hija: recibe el ctx
	cobro.SetAttributes(attribute.Int("total", 250))
	cobro.End()
	compra.End()

	for _, s := range memoria.GetSpans() {
		fmt.Println(s.Name, "tiene madre:", s.Parent.IsValid(), s.Attributes)
	}
}
