package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"namntt/system-server-manage-go/models"
	"namntt/system-server-manage-go/monitors"
	"namntt/system-server-manage-go/processor"
)

func main() {
	var wg sync.WaitGroup

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	monitorList := []models.Monitor{
		&monitors.CPUMonitor{},
		&monitors.MemMonitor{},
		&monitors.NetMonitor{},
		&monitors.DiskMonitor{},
	}

	statCh := make(chan models.SystemStat)

	for _, m := range monitorList {
		wg.Add(1)
		go processor.RunMonitor(ctx, &wg, statCh, m)
	}

	go func() {
		for stat := range statCh {
			models.StatMutex.Lock()
			models.Stats[stat.Name] = stat
			models.StatMutex.Unlock()
		}
	}()

	ticker := time.NewTicker(3 * time.Second)

	go func() {
		for range ticker.C {
			fmt.Println("=== System status ===")
			for _, stat := range models.Stats {
				models.StatMutex.Lock()
				fmt.Printf("[%s] %s\n", stat.Name, stat.Value)
				models.StatMutex.Unlock()
			}
			processor.GetTopProcesses(ctx)

		}
	}()

	time.Sleep(20 * time.Second)

	cancel()
	wg.Wait()
	close(statCh)
	ticker.Stop()
}
