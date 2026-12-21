package models

import "context"

type SystemStat struct {
	Name  string
	Value string
}

type Monitor interface {
	Name() string
	Check(ctx context.Context) string
}
