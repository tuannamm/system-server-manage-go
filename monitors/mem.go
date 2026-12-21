package monitors

import (
	"context"
	"fmt"

	"github.com/shirou/gopsutil/v4/mem"
)

type MemMonitor struct{}

func (m *MemMonitor) Name() string {
	return "MEM"
}

func (m *MemMonitor) Check(ctx context.Context) string {
	vmStat, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return "N/A"
	}
	fmt.Printf("%.2f%%", vmStat)

	return ""
}
