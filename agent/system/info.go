package system

import (
	"context"
	"os"
	"runtime"

	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/net"
)

type OSInfo struct {
	Type     string `json:"type"`
	Family   string `json:"family"`
	Platform string `json:"platform"`
	Version  string `json:"version"`
}

type NetworkInfo struct {
	Name string   `json:"name"`
	IP   []string `json:"ip"`
	MAC  string   `json:"mac"`
}

type SystemInfo struct {
	Hostname string        `json:"hostname"`
	Arch     string        `json:"arch"`
	Kernel   string        `json:"kernel"`
	OS       OSInfo        `json:"os"`
	Uptime   uint64        `json:"uptime"` // uptime in milliseconds
	Network  []NetworkInfo `json:"network"`
	Errors   []string      `json:"errors"`
}

// Info returns system information, which is info that should generally not change often.
func Info(ctx context.Context) *SystemInfo {
	info := &SystemInfo{}

	info.OS.Type = runtime.GOOS
	info.Arch = runtime.GOARCH

	if hostname, err := os.Hostname(); err == nil {
		info.Hostname = hostname
	} else {
		info.Errors = append(info.Errors, "Hostname: "+err.Error())
	}

	// OS
	hostInfo, err := host.InfoWithContext(ctx)
	if err != nil {
		info.Errors = append(info.Errors, "OS: "+err.Error())
	} else {
		info.Kernel = hostInfo.KernelVersion
		info.OS.Family = hostInfo.PlatformFamily
		info.OS.Platform = hostInfo.Platform
		info.OS.Version = hostInfo.PlatformVersion
		info.Uptime = hostInfo.Uptime
	}

	// Network
	ifaces, err := net.InterfacesWithContext(ctx)
	if err != nil {
		info.Errors = append(info.Errors, "Network: "+err.Error())
	} else {
		for _, iface := range ifaces {
			addrs := make([]string, len(iface.Addrs))
			for i, addr := range iface.Addrs {
				addrs[i] = addr.Addr
			}
			info.Network = append(info.Network, NetworkInfo{
				Name: iface.Name,
				IP:   addrs,
				MAC:  iface.HardwareAddr,
			})
		}
	}

	return info
}
