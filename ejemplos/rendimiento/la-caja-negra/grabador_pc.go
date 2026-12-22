package main

import (
	"bytes"
	"fmt"
	"runtime/trace"
	"time"
)

func main() {
	caja := trace.NewFlightRecorder(trace.FlightRecorderConfig{
		MinAge:   5 * time.Second, // al menos lo de los últimos 5 s
		MaxBytes: 10 << 20,        // sin pasar de unos 10 MB
	})
	if err := caja.Start(); err != nil {
		panic(err)
	}
	defer caja.Stop()

	inicio := time.Now()
	time.Sleep(20 * time.Millisecond) // una petición lenta

	if time.Since(inicio) > 10*time.Millisecond {
		var b bytes.Buffer // en tu servidor, un archivo
		n, err := caja.WriteTo(&b)
		fmt.Println("guardado:", n > 0, err)
	}
}
