package processor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"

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

func GetTopProcesses(ctx context.Context) string {
	vmStat, err := mem.VirtualMemoryWithContext(ctx)
	processes, err := process.ProcessesWithContext(ctx)
	if err != nil && len(processes) == 0 {
		return "N/A"
	}

	totalMemory := vmStat.Total

	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, p := range processes {
		wg.Add(1)
		go func(proc *process.Process) {
			defer wg.Done()

			select {
			case <-ctx.Done():
				return
			default:
				name, err := p.NameWithContext(ctx)
				if err != nil {
					return
				}

				cpuPercent, err := p.CPUPercentWithContext(ctx)
				if err != nil {
					return
				}

				memInfo, err := p.MemoryInfoWithContext(ctx)
				if err != nil {
					return
				}

				ramPercent := (float64(memInfo.RSS) / float64(totalMemory)) * 100

				createTime, err := proc.CreateTimeWithContext(ctx)
				if err != nil {
					return
				}

				// Time Unix là tổng số giây từ mốc thời gian 1970-01-01 00:00:00 UTC đến hiện tại
				// Vì createTime là milliseconds nên cần phải chia 1000 để convert thành second
				runningTime := time.Since(time.Unix(createTime/1000, 0))

				if cpuPercent > 5 || ramPercent > 5 {
					mu.Lock()
					fmt.Println("-=-=-=-=-=-=-=-")

					procStat := models.ProcStat{
						PID:         proc.Pid,
						Name:        name,
						CPU:         cpuPercent,
						Memory:      memInfo.RSS,
						RamPercent:  ramPercent,
						RunningTime: runningTime,
					}

					fmt.Printf("%+v\n", procStat)
					mu.Unlock()
				}
			}

		}(p)

	}

	wg.Wait()
	return ""
}
