package system

import (
	"context"

	"github.com/shirou/gopsutil/v4/process"
)

type Process struct {
	PID           int32                   `json:"pid"`
	PPID          int32                   `json:"ppid"`
	CWD           string                  `json:"cwd"`
	Name          string                  `json:"name"`
	Executable    string                  `json:"executable"`
	Cmdline       []string                `json:"cmdline"`
	Username      string                  `json:"username"`
	UID           uint32                  `json:"uid"`
	EUID          uint32                  `json:"euid"`
	GID           uint32                  `json:"gid"`
	EGID          uint32                  `json:"egid"`
	Status        []string                `json:"status"`
	CreateTime    int64                   `json:"createTime"`
	NumFDs        int32                   `json:"numFDs"`
	NumThreads    int32                   `json:"numThreads"`
	CPUPercent    float32                 `json:"cpuPercent"`
	MemoryPercent float32                 `json:"memoryPercent"`
	Memory        *process.MemoryInfoStat `json:"memory"`
	IOCounters    *process.IOCountersStat `json:"ioCounters"`
}

func Processes(ctx context.Context) ([]Process, error) {
	allProcs, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return nil, err
	}

	procs := make([]Process, len(allProcs))
	for i, proc := range allProcs {
		p := Process{
			PID: proc.Pid,
		}

		if ppid, err := proc.PpidWithContext(ctx); err == nil {
			p.PPID = ppid
		}

		if cwd, err := proc.CwdWithContext(ctx); err == nil {
			p.CWD = cwd
		}

		if name, err := proc.NameWithContext(ctx); err == nil {
			p.Name = name
		}

		if exe, err := proc.ExeWithContext(ctx); err == nil {
			p.Executable = exe
		}

		if cmdline, err := proc.CmdlineSliceWithContext(ctx); err == nil {
			p.Cmdline = cmdline
		}

		if username, err := proc.UsernameWithContext(ctx); err == nil {
			p.Username = username
		}

		if uids, err := proc.UidsWithContext(ctx); err == nil {
			if (len(uids)) > 0 {
				p.UID = uids[0]
			}
			if (len(uids)) > 1 {
				p.EUID = uids[1]
			}
		}

		if gids, err := proc.GidsWithContext(ctx); err == nil {
			if (len(gids)) > 0 {
				p.GID = gids[0]
			}
			if (len(gids)) > 1 {
				p.EGID = gids[1]
			}
		}

		if status, err := proc.StatusWithContext(ctx); err == nil {
			p.Status = status
		}

		if createTime, err := proc.CreateTimeWithContext(ctx); err == nil {
			p.CreateTime = createTime
		}

		if numFDs, err := proc.NumFDsWithContext(ctx); err == nil {
			p.NumFDs = numFDs
		}

		if numThreads, err := proc.NumThreadsWithContext(ctx); err == nil {
			p.NumThreads = numThreads
		}

		if cpuPct, err := proc.CPUPercentWithContext(ctx); err == nil {
			p.CPUPercent = float32(cpuPct)
		}

		if memPct, err := proc.MemoryPercentWithContext(ctx); err == nil {
			p.MemoryPercent = memPct
		}

		if memory, err := proc.MemoryInfoWithContext(ctx); err == nil {
			p.Memory = memory
		}

		if ioCounters, err := proc.IOCountersWithContext(ctx); err == nil {
			p.IOCounters = ioCounters
		}

		procs[i] = p
	}

	return procs, nil
}
