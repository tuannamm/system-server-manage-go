package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

type CPUMonitor struct{}

func (m *CPUMonitor) Check(ctx context.Context) string {
	percent, err := cpu.PercentWithContext(ctx, 1*time.Second, false)
	if err != nil {
		return "N/A"
	}

	value := fmt.Sprintf("%.2f%%", percent[0])

	return value
}

func RunMonitor(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			monitor := CPUMonitor{}
			cpuPercent := monitor.Check(ctx)
			fmt.Println(cpuPercent)
		}

	}
}

func main() {
	var wg sync.WaitGroup

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wg.Add(1)
	go RunMonitor(ctx, &wg)

	wg.Wait()
	cancel()
}
