package system

import (
	"context"

	"github.com/andyjsmith/quicksand/agent/internal/pb"
	"github.com/shirou/gopsutil/v4/process"
)

func Processes(ctx context.Context) (*pb.ProcessList, error) {
	allProcs, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return nil, err
	}

	procs := make([]*pb.ProcessList_Process, len(allProcs))
	for i, proc := range allProcs {
		p := pb.ProcessList_Process_builder{
			Pid: &proc.Pid,
		}.Build()

		if ppid, err := proc.PpidWithContext(ctx); err == nil {
			p.SetPpid(ppid)
		}

		if cwd, err := proc.CwdWithContext(ctx); err == nil {
			p.SetCwd(cwd)
		}

		if name, err := proc.NameWithContext(ctx); err == nil {
			p.SetName(name)
		}

		if exe, err := proc.ExeWithContext(ctx); err == nil {
			p.SetExecutable(exe)
		}

		if cmdline, err := proc.CmdlineSliceWithContext(ctx); err == nil {
			p.SetCmdline(cmdline)
		}

		if username, err := proc.UsernameWithContext(ctx); err == nil {
			p.SetUsername(username)
		}

		if uids, err := proc.UidsWithContext(ctx); err == nil {
			if (len(uids)) > 0 {
				p.SetUid(uids[0])
			}
			if (len(uids)) > 1 {
				p.SetEuid(uids[1])
			}
		}

		if gids, err := proc.GidsWithContext(ctx); err == nil {
			if (len(gids)) > 0 {
				p.SetGid(gids[0])
			}
			if (len(gids)) > 1 {
				p.SetEgid(gids[1])
			}
		}

		if status, err := proc.StatusWithContext(ctx); err == nil {
			p.SetStatus(status)
		}

		if createTime, err := proc.CreateTimeWithContext(ctx); err == nil {
			p.SetCreateTime(createTime)
		}

		if numFDs, err := proc.NumFDsWithContext(ctx); err == nil {
			p.SetNumFds(numFDs)
		}

		if numThreads, err := proc.NumThreadsWithContext(ctx); err == nil {
			p.SetNumThreads(numThreads)
		}

		if cpuPct, err := proc.CPUPercentWithContext(ctx); err == nil {
			p.SetCpuPercent(float32(cpuPct))
		}

		if memPct, err := proc.MemoryPercentWithContext(ctx); err == nil {
			p.SetMemoryPercent(memPct)
		}

		if memory, err := proc.MemoryInfoWithContext(ctx); err == nil {
			p.SetMemory(pb.ProcessList_Process_Memory_builder{
				Rss:    &memory.RSS,
				Vms:    &memory.VMS,
				Hwm:    &memory.HWM,
				Data:   &memory.Data,
				Stack:  &memory.Stack,
				Locked: &memory.Locked,
				Swap:   &memory.Swap,
			}.Build())
		}

		if ioCounters, err := proc.IOCountersWithContext(ctx); err == nil {
			p.SetIoCounters(pb.ProcessList_Process_IOCounters_builder{
				ReadCount:      &ioCounters.ReadCount,
				WriteCount:     &ioCounters.WriteCount,
				ReadBytes:      &ioCounters.ReadBytes,
				WriteBytes:     &ioCounters.WriteBytes,
				DiskReadBytes:  &ioCounters.DiskReadBytes,
				DiskWriteBytes: &ioCounters.DiskWriteBytes,
			}.Build())
		}

		procs[i] = p
	}

	return pb.ProcessList_builder{Processes: procs}.Build(), nil
}
