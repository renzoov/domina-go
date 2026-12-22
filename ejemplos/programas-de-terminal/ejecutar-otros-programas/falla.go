package main

import (
	"errors"
	"fmt"
	"os/exec"
)

func main() {
	_, err := exec.LookPath("programa-que-no-existe")
	fmt.Println("¿no está?", errors.Is(err, exec.ErrNotFound))

	err = exec.Command("go", "orden-inventada").Run()
	if e, ok := errors.AsType[*exec.ExitError](err); ok {
		fmt.Println("terminó con código", e.ExitCode())
	}
}
