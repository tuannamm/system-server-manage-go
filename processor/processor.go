package processor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"namntt/system-server-manage-go/monitors"
)

func RunMonitor(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cpu := monitors.CPUMonitor{}
			cpuPercent := cpu.Check(ctx)
			fmt.Printf("%s : %s\n", cpu.Name(), cpuPercent)

			mem := monitors.MemMonitor{}
			memPercent := mem.Check(ctx)
			fmt.Printf("%s : %s\n", mem.Name(), memPercent)

		}

	}
}
