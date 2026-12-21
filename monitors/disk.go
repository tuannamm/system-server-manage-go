package monitors

import (
	"context"
	"fmt"
	"runtime"

	"github.com/shirou/gopsutil/v4/disk"
)

type DiskMonitor struct{}

func (m *DiskMonitor) Name() string {
	return "CPU"
}

func (m *DiskMonitor) Check(ctx context.Context) string {
	path := "/"
	if runtime.GOOS == "windows" {
		path = "C:"
	}

	diskStat, err := disk.UsageWithContext(ctx, path)
	if err != nil {
		return "N/A"
	}

	value := fmt.Sprintf("%.2f%% used", diskStat.UsedPercent)

	return value
}
