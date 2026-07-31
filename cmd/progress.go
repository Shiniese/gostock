package cmd

import (
	"fmt"
	"os"
	"sync/atomic"
	"time"
)

type ProgressBar struct {
	total     int64
	current   int64
	enabled   bool
	startTime time.Time
	label     string
}

func NewProgressBar(total int, label string, enabled bool) *ProgressBar {
	return &ProgressBar{
		total:     int64(total),
		enabled:   enabled,
		startTime: time.Now(),
		label:     label,
	}
}

func (p *ProgressBar) Inc() {
	cur := atomic.AddInt64(&p.current, 1)
	if !p.enabled || p.total == 0 {
		return
	}
	pct := float64(cur) * 100 / float64(p.total)
	fmt.Fprintf(os.Stderr, "\r%s: %d/%d (%.0f%%)", p.label, cur, p.total, pct)
}

func (p *ProgressBar) Done() {
	if !p.enabled {
		return
	}
	elapsed := time.Since(p.startTime).Round(time.Second)
	fmt.Fprintf(os.Stderr, "\r%s: %d/%d (100%%) — 耗时 %s\n", p.label, p.total, p.total, elapsed)
}
