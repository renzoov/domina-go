package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
)

func pedir(ctx context.Context, direccion string) (float64, error) {
	r, err := http.NewRequestWithContext(ctx, "GET", direccion, nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("código %d", resp.StatusCode)
	}
	var d struct{ Precio float64 }
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		return 0, err
	}
	return d.Precio, nil
}

func main() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dolar" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"precio": 3.75}`)
	}))
	defer s.Close()
	fmt.Println(pedir(context.Background(), s.URL+"/dolar"))
	fmt.Println(pedir(context.Background(), s.URL+"/euro"))
}
