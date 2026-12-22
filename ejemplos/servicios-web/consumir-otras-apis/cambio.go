package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

type Cambio struct {
	Moneda string  `json:"moneda"`
	Precio float64 `json:"precio"`
}

var cliente = &http.Client{Timeout: 5 * time.Second}

func pedir(ctx context.Context, direccion string) (Cambio, error) {
	var c Cambio
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, direccion, nil)
	if err != nil {
		return c, err
	}
	resp, err := cliente.Do(req)
	if err != nil {
		return c, fmt.Errorf("pedir cambio: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return c, fmt.Errorf("pedir cambio: contestó %s", resp.Status)
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&c)
	return c, err
}

func main() {
	falsa := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"moneda":"USD","precio":3.75}`)
	}))
	defer falsa.Close()
	fmt.Println(pedir(context.Background(), falsa.URL))
}
