package main

import (
	"fmt"
	"net/http/httptest"
)

func main() {
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "text/event-stream")
	fmt.Fprint(w, "event: precio\n")
	fmt.Fprint(w, "data: 30\n")
	fmt.Printf("%q\n", w.Body.String())
}
