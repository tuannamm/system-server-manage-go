package main

import (
	"context"
	"sync"
	"time"

	"namntt/system-server-manage-go/processor"
)

func main() {
	var wg sync.WaitGroup

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wg.Add(1)
	go processor.RunMonitor(ctx, &wg)

	time.Sleep(60 * time.Second)

	wg.Wait()
	cancel()
}
