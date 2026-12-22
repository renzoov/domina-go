package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func main() {
	ctx, cancelar := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancelar()

	salida, err := exec.CommandContext(ctx, "go", "env", "GOVERSION").Output()
	if err != nil {
		fmt.Println("no se pudo:", err)
		return
	}
	fmt.Println(strings.HasPrefix(string(salida), "go1."))
}
