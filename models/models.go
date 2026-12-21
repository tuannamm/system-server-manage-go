package models

import (
	"context"
	"sync"
)

type SystemStat struct {
	Name  string
	Value string
}

type Monitor interface {
	Name() string
	Check(ctx context.Context) string
}

var (
	StatMutex sync.Mutex

	Stats = map[string]SystemStat{}
)
