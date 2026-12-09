package check

import (
	"context"
	"errors"
	"fmt"
	"syscall"

	"bonkey-watchdog/internal/policy"
)

// UsageFunc reports how full the filesystem holding path is, in percent.
type UsageFunc func(path string) (usedPercent float64, err error)

// DiskConfig configures NewDisk.
type DiskConfig struct {
	Path           string
	MaxUsedPercent float64
	Usage          UsageFunc // optional; defaults to statfs
}

// Disk fails when the filesystem at Path is fuller than MaxUsedPercent.
type Disk struct {
	path  string
	max   float64
	usage UsageFunc
}

// NewDisk validates cfg and returns a Disk check.
func NewDisk(cfg DiskConfig) (*Disk, error) {
	if cfg.Path == "" {
		return nil, errors.New("disk check: path is required")
	}
	if cfg.MaxUsedPercent < 0 || cfg.MaxUsedPercent > 100 {
		return nil, fmt.Errorf("disk check: max_used_percent must be 0-100, got %v", cfg.MaxUsedPercent)
	}
	if cfg.Usage == nil {
		cfg.Usage = statfsUsage
	}
	return &Disk{path: cfg.Path, max: cfg.MaxUsedPercent, usage: cfg.Usage}, nil
}

func newDiskFromSpec(spec policy.CheckSpec) (Checker, error) {
	return NewDisk(DiskConfig{Path: spec.Path, MaxUsedPercent: spec.MaxUsedPercent})
}

// Check implements Checker.
func (d *Disk) Check(ctx context.Context) Result {
	if err := ctx.Err(); err != nil {
		return Result{Detail: err.Error()}
	}
	used, err := d.usage(d.path)
	if err != nil {
		return Result{Detail: err.Error()}
	}
	if used > d.max {
		return Result{Detail: fmt.Sprintf("%s is %.1f%% used (max %.1f%%)", d.path, used, d.max)}
	}
	return Result{OK: true, Detail: fmt.Sprintf("%s is %.1f%% used", d.path, used)}
}

func statfsUsage(path string) (float64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, fmt.Errorf("statfs %s: %w", path, err)
	}
	if st.Blocks == 0 {
		return 0, fmt.Errorf("statfs %s: filesystem reports zero blocks", path)
	}
	return 100 * float64(st.Blocks-st.Bavail) / float64(st.Blocks), nil
}
