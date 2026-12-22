package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func crear(w http.ResponseWriter, r *http.Request) {
	var texto string
	if err := json.NewDecoder(r.Body).Decode(&texto); err != nil {
		http.Error(w, "JSON no válido", http.StatusBadRequest)
	}
	fmt.Printf("guardo %q\n", texto)
}

func main() {
	w := httptest.NewRecorder()
	crear(w, httptest.NewRequest("POST", "/", strings.NewReader("roto")))
	fmt.Println(w.Code)
}
