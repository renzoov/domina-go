package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	padre, a := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer a()
	hijo, b := context.WithTimeout(padre, time.Hour)
	defer b()
	<-hijo.Done()
	fmt.Println(hijo.Err() == context.DeadlineExceeded, time.Hour > 0)
}
