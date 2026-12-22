package main

import (
	"crypto/rand"
	"fmt"
	"net/http"
)

func nueva() *http.Cookie {
	return &http.Cookie{
		Name:     "sesion",
		Value:    rand.Text(), // al azar, imposible de adivinar
		Path:     "/",
		MaxAge:   7 * 24 * 3600,
		HttpOnly: true,                 // los scripts no la ven
		Secure:   true,                 // solo por HTTPS
		SameSite: http.SameSiteLaxMode, // otras webs no la usan
	}
}

func main() {
	c := nueva()
	fmt.Println(len(c.Value) >= 26, c.HttpOnly, c.Secure)
}
