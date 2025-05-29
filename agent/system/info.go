package system

import (
	"context"
	"os"
	"runtime"

	"github.com/andyjsmith/quicksand/agent/internal/pb"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/net"
)

func ref[T any](d T) *T {
	return &d
}

// Info returns system information, which is info that should generally not change often.
func Info(ctx context.Context) (*pb.SystemInfo, error) {
	info := pb.SystemInfo_builder{
		Os: pb.SystemInfo_OperatingSystem_builder{
			Type: ref(runtime.GOOS),
		}.Build(),
		Arch:     ref(runtime.GOARCH),
		Networks: make([]*pb.SystemInfo_Network, 0),
		Errors:   make([]string, 0),
	}.Build()

	if hostname, err := os.Hostname(); err == nil {
		info.SetHostname(hostname)
	} else {
		info.SetErrors(append(info.GetErrors(), "Hostname: "+err.Error()))
	}

	// OS
	hostInfo, err := host.InfoWithContext(ctx)
	if err != nil {
		info.SetErrors(append(info.GetErrors(), "OS: "+err.Error()))
	} else {
		info.SetKernel(hostInfo.KernelVersion)
		info.GetOs().SetFamily(hostInfo.PlatformFamily)
		info.GetOs().SetPlatform(hostInfo.Platform)
		info.GetOs().SetVersion(hostInfo.PlatformVersion)
		info.SetUptime(hostInfo.Uptime)
	}

	// Network
	ifaces, err := net.InterfacesWithContext(ctx)
	if err != nil {
		info.SetErrors(append(info.GetErrors(), "Network: "+err.Error()))
	} else {
		for _, iface := range ifaces {
			addrs := make([]string, len(iface.Addrs))
			for i, addr := range iface.Addrs {
				addrs[i] = addr.Addr
			}
			info.SetNetworks(append(info.GetNetworks(), pb.SystemInfo_Network_builder{
				Name: &iface.Name,
				Ip:   addrs,
				Mac:  &iface.HardwareAddr,
			}.Build()))
		}
	}

	return info, nil
}
