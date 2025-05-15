---
sidebar_position: 2
---

# Networks

Quicksand needs its own management network to communicate with its virtual machines. This is where remote desktop, file transfer, and agent traffic transport between the VMs and Quicksand, and does not connect to the internet.

## Prerequisites

In order for DHCP to function in SDN, you need to install dnsmasq[^1]. Run the following on your Proxmox host:
[^1]: https://pve.proxmox.com/pve-docs/chapter-pvesdn.html#pvesdn_install_dhcp_ipam.

```shell
apt update
apt install dnsmasq
# disable default instance
systemctl disable --now dnsmasq
```

## SDN

### Create a zone

To get started with configuring SDN, click on your _Datacenter_ in Proxmox.

![Datacenter](datacenter.png)

Next, expand _SDN_ and go to _Zones_. Add a new _Simple_ zone.

Set to the ID to `qsand` and enable `Automatic DHCP` (you may need to check the advanced checkbox). Add the zone.

![Add a simple zone](zone.png)

### Create a VNet

Now go to _VNets_. Create a new VNet with the name `qsand` and set it to the `qsand` zone you created.

![Add a VNet](vnet.png)

### Create a subnet

Select the `qsand` VNet you created and on the right create a new subnet.

Give it a subnet large enough to fit all deployed VMs. Add a gateway IP that will be used for DHCP.

![Add a subnet](subnet.png)

Go to the `DHCP Ranges` tab and add a range, reserving an address for the gateway.

![DHCP ranges](subnet-dhcp.png)

### Apply your changes

Once your zone, VNet, and subnet are created, go back to the main _SDN_ page and click `Apply`.

## Firewall

### Enable firewall on the datacenter

For firewall rules to work, you first need to enable the firewall at the datacenter level. Go to your Datacenter -> Firewall -> Options -> Firewall: Yes

### Create a security group

Create a security group by going to Datacenter -> Firewall -> Security Group. Name it `qsand-mgmt`.

![Create security group](create-security-group.png)

Add 3 firewall rules:

| Num | Direction | Action | Source            | Comment                |
|-----|-----------|--------|-------------------|------------------------|
| 0   | in        | ACCEPT | +guest-ipam-\<id> | accept in from manager |
| 1   | in        | DROP   | _leave blank_     | drop all in            |
| 2   | out       | DROP   | _leave blank_     | drop all out           |

For the first rule, select the dynamic IPAM rule for your manager VM. The number corresponds to your VM's ID in Proxmox.

All other fields should be left blank / default.

Make sure all rules are enabled and they are in the correct order.

The final security group should resemble the following:

![Security group rules](security-group-rules.png)

Enable the firewall on the template

Add this security group to every template on the `net0` interface

Other interfaces on the template will have no firewall rules (allow all out) since they will be dynamically added for internet access