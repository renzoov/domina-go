package main

import (
	"fmt"
	"net/http/httptest"
	"sync"

	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	var wg sync.WaitGroup
	r.GET("/", func(c *gin.Context) {
		wg.Go(func() {
			_ = c.Request.URL.Path
		})
		c.String(200, "ok")
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	wg.Wait()
	fmt.Println(w.Body)
}
