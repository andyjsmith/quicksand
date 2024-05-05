package proxmox

import (
	"context"
	"log/slog"
	"strconv"

	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Templates() error {
	vms, err := c.Node.VirtualMachines(context.Background())
	if err != nil {
		return err
	}

	slog.Info("Found " + strconv.Itoa(len(vms)) + " VMs")

	templates := []*proxmox.VirtualMachine{}
	for _, vm := range vms {
		if vm.Template {
			// if vm.Tags
			templates = append(templates, vm)
			slog.Debug("VM Name: " + vm.Name)
		}
	}

	slog.Info(strconv.Itoa(len(templates)))
	return nil
}
