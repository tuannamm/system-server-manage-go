package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"namntt/system-server-manage-go/models"
	"namntt/system-server-manage-go/processor"
)

func main() {
	var wg sync.WaitGroup

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	statCh := make(chan models.SystemStat)

	wg.Add(1)
	go processor.RunMonitor(ctx, &wg, statCh)

	go func() {
		for stat := range statCh {
			fmt.Println(stat)
		}
	}()

	time.Sleep(60 * time.Second)

	wg.Wait()
	cancel()
}
