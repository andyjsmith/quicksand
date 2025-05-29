package system

import (
	"context"
	"time"

	"github.com/andyjsmith/quicksand/agent/internal/pb"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

// Stats returns system statistics, which may change frequently.
func Stats(ctx context.Context) (*pb.SystemStats, error) {
	stats := pb.SystemStats_builder{
		Memory: &pb.SystemStats_Memory{},
		Cpu:    &pb.SystemStats_CPU{},
		Disk:   make([]*pb.SystemStats_Disk, 0),
		Errors: make([]string, 0),
	}.Build()

	// Memory
	memory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		stats.SetErrors(append(stats.GetErrors(), "Memory: "+err.Error()))
	} else {
		stats.GetMemory().SetTotal(memory.Total)
		stats.GetMemory().SetFree(memory.Free)
		stats.GetMemory().SetUsed(memory.Used)
		stats.GetMemory().SetAvailable(memory.Available)
	}
	swap, err := mem.SwapMemoryWithContext(ctx)
	if err != nil {
		stats.SetErrors(append(stats.GetErrors(), "Memory Swap: "+err.Error()))
	} else {
		stats.GetMemory().SetSwapTotal(swap.Total)
		stats.GetMemory().SetSwapFree(swap.Free)
		stats.GetMemory().SetSwapUsed(swap.Used)
	}

	// CPU
	physical, err := cpu.CountsWithContext(ctx, false)
	if err != nil {
		stats.SetErrors(append(stats.GetErrors(), "CPU Physical: "+err.Error()))
	} else {
		stats.GetCpu().SetPhysical(int32(physical))
	}
	logical, err := cpu.CountsWithContext(ctx, true)
	if err != nil {
		stats.SetErrors(append(stats.GetErrors(), "CPU Logical: "+err.Error()))
	} else {
		stats.GetCpu().SetLogical(int32(logical))
	}
	percent, err := cpu.PercentWithContext(ctx, time.Second, false)
	if err != nil {
		stats.SetErrors(append(stats.GetErrors(), "CPU Percent: "+err.Error()))
	} else if len(percent) == 0 {
		stats.SetErrors(append(stats.GetErrors(), "CPU Percent: no data"))
	} else {
		stats.GetCpu().SetUsage(float32(percent[0]))
	}

	// Disk
	partitions, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		stats.SetErrors(append(stats.GetErrors(), "Disk: "+err.Error()))
	} else {
		for _, p := range partitions {
			d := pb.SystemStats_Disk_builder{
				Mountpoint: &p.Mountpoint,
				Filesystem: &p.Fstype,
			}.Build()
			usage, err := disk.UsageWithContext(ctx, p.Mountpoint)
			if err != nil {
				stats.SetErrors(append(stats.GetErrors(), "Disk Usage: "+err.Error()))
			} else {
				d.SetTotal(usage.Total)
				d.SetFree(usage.Free)
				d.SetUsed(usage.Used)
			}
			stats.SetDisk(append(stats.GetDisk(), d))
		}
	}

	return stats, nil
}
