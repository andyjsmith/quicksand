package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

// SetVMFirewall enables the firewall on the VM, sets the policies to drop by default,
// and adds a rule to allow communication to the manager.
func (c *Client) SetVMFirewall(vmid int, iface string, managerIP string) error {
	vm, err := c.Node.VirtualMachine(context.Background(), vmid)
	if err != nil {
		return err
	}

	// Enable the firewall and set defaults to drop
	err = vm.FirewallOptionSet(context.Background(), &proxmox.FirewallVirtualMachineOption{
		Enable:    true,
		Dhcp:      true,
		Ipfilter:  true,
		Macfilter: true,
		Ntp:       true,
		PolicyIn:  "DROP",
		PolicyOut: "DROP",
		Radv:      false,
	})

	if err != nil {
		return err
	}

	// Allow all communication from Quicksand manager
	err = vm.FirewallRulesCreate(context.Background(), &proxmox.FirewallRule{
		Type:    "in",
		Action:  "ACCEPT",
		Comment: "QUICKSAND DO NOT REMOVE: Allow all communication from Quicksand manager",
		Enable:  1,
		Iface:   iface,
		Proto:   "tcp",
		Source:  managerIP,
	})

	if err != nil {
		return err
	}

	return nil
}

// SetManagerFirewall enables the firewall on the manager and adds a rule to drop traffic on the management interface.
func (c *Client) SetManagerFirewall(vmid int, managementIface string) error {
	vm, err := c.Node.VirtualMachine(context.Background(), vmid)
	if err != nil {
		return err
	}

	// Enable the firewall
	err = vm.FirewallOptionSet(context.Background(), &proxmox.FirewallVirtualMachineOption{
		Enable:    true,
		Dhcp:      true,
		Ipfilter:  true,
		Macfilter: true,
		Ntp:       true,
		PolicyIn:  "ACCEPT",
		PolicyOut: "ACCEPT",
		Radv:      false,
	})

	if err != nil {
		return err
	}

	// Disallow all inbound traffic on management interface (we shouldn't touch other interfaces)
	err = vm.FirewallRulesCreate(context.Background(), &proxmox.FirewallRule{
		Type:    "in",
		Action:  "DROP",
		Comment: "QUICKSAND DO NOT REMOVE: Disallow all inbound traffic on management interface",
		Enable:  1,
		Iface:   managementIface,
	})

	if err != nil {
		return err
	}

	return nil
}
