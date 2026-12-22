package processor

import (
	"context"
	"fmt"
	"sort"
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
	var output string
	vmStat, err := mem.VirtualMemoryWithContext(ctx)
	processes, err := process.ProcessesWithContext(ctx)
	if err != nil && len(processes) == 0 {
		return "N/A"
	}

	totalMemory := vmStat.Total

	var mu sync.Mutex
	var wg sync.WaitGroup
	var cpuList, memList []models.ProcStat

	procChan := make(chan models.ProcStat, len(processes))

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

					procStat := models.ProcStat{
						PID:         proc.Pid,
						Name:        name,
						CPU:         cpuPercent,
						Memory:      memInfo.RSS,
						RamPercent:  ramPercent,
						RunningTime: runningTime,
					}

					procChan <- procStat

					fmt.Printf("%+v\n", procStat)
					mu.Unlock()
				}
			}

		}(p)

	}

	go func() {
		wg.Wait()
		close(procChan)
	}()

	for stat := range procChan {
		if stat.CPU > 5 {
			cpuList = append(cpuList, stat)
		}

		if stat.RamPercent > 5 {
			memList = append(memList, stat)
		}
	}

	sort.Slice(cpuList, func(i, j int) bool {
		return cpuList[i].CPU > cpuList[j].CPU
	})

	sort.Slice(memList, func(i, j int) bool {
		return memList[i].CPU > memList[j].CPU
	})

	output += "== Top 5 CPU consuming processes =="
	for i := 0; i < len(cpuList) && i < 5; i++ {
		output += fmt.Sprintf("[%d] %s - CPU: %.2f%% - RAM: %.2f MB (%.2f%%) - Running: %s \n",
			cpuList[i].PID,
			cpuList[i].Name,
			cpuList[i].CPU,
			float64(cpuList[i].Memory)/1024.0/1024.0,
			cpuList[i].RamPercent,
			cpuList[i].RunningTime,
		)
	}

	output += "== Top 5 RAM consuming processes =="
	for i := 0; i < len(memList) && i < 5; i++ {
		output += fmt.Sprintf("[%d] %s - CPU: %.2f%% - RAM: %.2f MB (%.2f%%) - Running: %s \n",
			memList[i].PID,
			memList[i].Name,
			memList[i].CPU,
			float64(memList[i].Memory)/1024.0/1024.0,
			memList[i].RamPercent,
			memList[i].RunningTime,
		)
	}

	return output
}
