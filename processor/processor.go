package processor

import (
	"context"
	"sync"
	"time"

	"namntt/system-server-manage-go/models"
)

func RunMonitor(ctx context.Context, wg *sync.WaitGroup, statCh chan<- models.SystemStat, monitor models.Monitor) {
	defer wg.Done()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			statCh <- models.SystemStat{
				Name:  monitor.Name(),
				Value: monitor.Check(ctx),
			}

		}

	}
}
