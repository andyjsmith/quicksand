package system

import (
	"context"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

type MemoryStats struct {
	Total     uint64 `json:"total"`
	Free      uint64 `json:"free"`
	Used      uint64 `json:"used"`
	Available uint64 `json:"available"`
	SwapTotal uint64 `json:"swapTotal"`
	SwapFree  uint64 `json:"swapFree"`
	SwapUsed  uint64 `json:"swapUsed"`
}

type CPUStats struct {
	Physical int     `json:"physical"`
	Logical  int     `json:"logical"`
	Usage    float64 `json:"usage"`
}

type DiskStats struct {
	Mountpoint string `json:"mountpoint"`
	Filesystem string `json:"filesystem"`
	Total      uint64 `json:"total"`
	Free       uint64 `json:"free"`
	Used       uint64 `json:"used"`
}

type SystemStats struct {
	Memory MemoryStats `json:"memory"`
	CPU    CPUStats    `json:"cpu"`
	Disk   []DiskStats `json:"disk"`
	Errors []string    `json:"errors"`
}

// Stats returns system statistics, which may change frequently.
func Stats(ctx context.Context) *SystemStats {
	stats := &SystemStats{}

	// Memory
	memory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		stats.Errors = append(stats.Errors, "Memory: "+err.Error())
	} else {
		stats.Memory.Total = memory.Total
		stats.Memory.Free = memory.Free
		stats.Memory.Used = memory.Used
		stats.Memory.Available = memory.Available
	}
	swap, err := mem.SwapMemoryWithContext(ctx)
	if err != nil {
		stats.Errors = append(stats.Errors, "Memory Swap: "+err.Error())
	} else {
		stats.Memory.SwapTotal = swap.Total
		stats.Memory.SwapFree = swap.Free
		stats.Memory.SwapUsed = swap.Used
	}

	// CPU
	physical, err := cpu.CountsWithContext(ctx, false)
	if err != nil {
		stats.Errors = append(stats.Errors, "CPU Physical: "+err.Error())
	} else {
		stats.CPU.Physical = physical
	}
	logical, err := cpu.CountsWithContext(ctx, true)
	if err != nil {
		stats.Errors = append(stats.Errors, "CPU Logical: "+err.Error())
	} else {
		stats.CPU.Logical = logical
	}
	percent, err := cpu.PercentWithContext(ctx, time.Second, false)
	if err != nil {
		stats.Errors = append(stats.Errors, "CPU Percent: "+err.Error())
	} else if len(percent) == 0 {
		stats.Errors = append(stats.Errors, "CPU Percent: no data")
	} else {
		stats.CPU.Usage = percent[0]
	}

	// Disk
	partitions, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		stats.Errors = append(stats.Errors, "Disk: "+err.Error())
	} else {
		for _, p := range partitions {
			d := DiskStats{
				Mountpoint: p.Mountpoint,
				Filesystem: p.Fstype,
			}
			usage, err := disk.UsageWithContext(ctx, p.Mountpoint)
			if err != nil {
				stats.Errors = append(stats.Errors, "Disk Usage: "+err.Error())
			} else {
				d.Total = usage.Total
				d.Free = usage.Free
				d.Used = usage.Used
			}
			stats.Disk = append(stats.Disk, d)
		}
	}

	return stats
}
