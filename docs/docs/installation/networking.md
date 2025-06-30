---
sidebar_position: 2
---

# Networking

Quicksand needs its own management network to communicate with its virtual machines. This is where remote desktop, file
transfer, and agent traffic transport between the VMs and Quicksand, and does not connect to the internet.

## Prerequisites

In order for DHCP to function in SDN, you need to install dnsmasq[^1]. Run the following on your Proxmox host:
[^1]: https://pve.proxmox.com/pve-docs/chapter-pvesdn.html#pvesdn_install_dhcp_ipam.

```shell
apt update
apt install dnsmasq
# disable default instance
systemctl disable --now dnsmasq
```

## Create a zone

To get started with configuring SDN, click on your _Datacenter_ in Proxmox.

![Datacenter](datacenter.png)

Next, expand _SDN_ and go to _Zones_. Add a new _Simple_ zone.

Set to the ID to `qsand` and enable `Automatic DHCP` (you may need to check the advanced checkbox). Add the zone.

![Add a simple zone](zone.png)

## Create the manager network

The manager network will be used strictly by the manager to communicate with the deployed sandbox VMs.

### Create a VNET

Now go to _VNets_. Create a new VNet with the name `qsmgr` and set it to the `qsand` zone you created. Do not check the
Isolate Ports option, as the manager needs to be able to communicate with the VMs.

![Add a manager VNet](qsmgr-net.png)

### Create a subnet

Select the `qsmgr` VNet you created and on the right create a new subnet.

Choose a subnet that will be used only for the manager. The range can be small. Add a gateway IP at the start of the
range.

![Add a manager subnet](qsmgr-subnet.png)

Go to the `DHCP Ranges` tab and add a range, reserving at least an address for the gateway.

![Manager DHCP ranges](qsmgr-dhcp.png)

## Create the sandbox network

The sandbox network is where all deployed sandbox VMs will reside. They will only be able to communicate with the
manager, not each other.

### Create a VNet

Create a new VNet with the name `qsvm` and set it to the `qsand` zone you created. **Check the `Isolate Ports` option.**

![Add a sandbox VNet](qsvm-net.png)

### Create a subnet

Select the `qsvm` VNet and create a new subnet. Give it a subnet large enough to fit the maximum number of deployed VMs
you expect to need. Add a gateway IP at the start of the range.

![Add a sandbox subnet](qsvm-subnet.png)

Go to the `DHCP Ranges` tab and add a range, reserving at least an address for the gateway.

![Sandbox DHCP ranges](qsvm-dhcp.png)

## Apply your changes

Once your simple zone, 2 VNets, and 2 subnets are created, go back to the main _SDN_ page and click `Apply`.

## Routing

Start your management VM with both its LAN interface and `qsmgr` interface connected.

In your VM, determine the which interface is your LAN and which is `qsmgr`.

Edit your network settings to auto-enable your `qsmgr` interface and add routes. In Debian, this is `/etc/network/interfaces`. Before modification, it should look like this:

```network
...
allow-hotplug ens18
auto ens18
iface ens18 inet dhcp
```

Modify it to add your second interface. Add a `post-up` command to add a route to your VM network:

```network
...
allow-hotplug ens18
auto ens18
iface ens18 inet dhcp

# highlight-start
allow-hotplug ens19
auto ens19
iface ens19 inet dhcp
    post-up   ip route add 10.0.1.0/24 via 10.0.0.1 dev ens19
    post-down ip route add 10.0.1.0/24 via 10.0.0.1 dev ens19
# highlight-end
```

Restart networking:

```shell
sudo systemctl restart networking
```

## Firewall

Enable the firewall at the datacenter level and on your management VM. In the VM's firewall options, change the Input Policy to `ALLOW`.

Add an implicit deny rule for all traffic from the Quicksand networks. Set the direction to `in`, action to `DROP`, and interface to the interface connected to `qsmgr` (in this example, `net0` is connected to LAN and `net1` is connected to `qsmgr`, so `net1` was chosen).

![Drop rule](manager-firewall-drop.png)

This will still allow traffic on your LAN interface, such as for accessing Quicksand's web interface, but will deny incoming traffic from `qsmgr`.

:::info

If you want your VM's Input Policy to stay on `DENY` for slightly increased safety, you will instead need to manually configure firewall rules to allow inbound traffic to Quicksand's web interface.

:::

## DHCP

You need to configure dnsmasq on Proxmox to hand out the correct routes in its DHCP offers.

This step needs to be performed after you configure SDN and enable its DHCP server.

Open a terminal on your Proxmox host and list your files in `/etc/dnsmasq.d/qsand/`. One should be named `10-qsvm.conf`.

Any changes to the SDN config in Proxmox will overwrite any changes to this file, so create a new file in that directory named `99-qsvm-override.conf`.  Add the following configuration: 

```ini
dhcp-option=tag:qsand-10.10.1.0-24,option:router
dhcp-option=tag:qsand-10.10.1.0-24,option:classless-static-route,10.10.0.0/24,10.10.1.1,10.10.1.0/24,10.10.1.1
```

Line 1 overrides the router option to being unset. We do not want the `qsvm` interface to install static routes which Proxmox tries to do by default.

Line 2 adds two static routes, one for the `qsvm` network itself, and a second for accessing `qsmgr` through the `qsvm` gateway.

// TODO: Add configuration for qsmgr and remove the Debian static route stuff above

Now restart dnsmasq with `systemctl restart dnsmasq@qsand.service`.