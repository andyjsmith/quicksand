# Slipstream consoles

[Slipstream](https://github.com/andyjsmith/slipstream) shares a VM's screen as
video, straight from QEMU on the Proxmox node. Compared with SPICE and VNC, it
shows many more pictures per second and reacts sooner, above all on large
screens and slow connections. It works from the boot menu on and needs nothing
installed in the guest, except for the clipboard.

It's optional, and set up per VM. Consoles use the first protocol a VM offers:
Slipstream, then SPICE, then VNC. All of them stay available in the console's
side panel, under Connection.

## Set it up

### 1. The Proxmox node

As root on each node that runs VMs, install the `slip-proxmox` package
(see [Slipstream's own guide](https://github.com/andyjsmith/slipstream)):

```sh
apt install ./slip-proxmox_VERSION_amd64.deb
```

Quicksand connects to it on **UDP port 47800**. If the Proxmox firewall is
on, let the Quicksand host in:

```sh
pvesh create /cluster/firewall/rules --type in --action ACCEPT --source <quicksand-mgmt-ip> \
  --proto udp --dport 47800 --enable 1 --comment "Quicksand Slipstream consoles"
```

Browsers never connect to the node: Quicksand passes everything on over its
own HTTPS port.

### 2. The templates

Turn it on for each template, as root on the node. VMs deployed from then on
have it:

```sh
slip-proxmox on <template-vmid>
qm set <template-vmid> --vga virtio,memory=64
```

- **It's a root-only setting.** `slip-proxmox on` changes the VM's `args`,
  which Proxmox lets only `root@pam` do, so Quicksand can't do it for you.
- **Existing VMs** need the same command, and then a full stop and start.
  Restarting from inside the guest isn't enough.
- **Display**: use `virtio`. Others work, but with at most 33 pictures per
  second and without resizing. `virtio-gl` doesn't work.

No new permissions are needed: Slipstream asks for `VM.Console`, which the
pool's `PVEVMAdmin` role includes.

### 3. Quicksand

- **HTTPS.** Browsers only decode video on secure pages. Over plain HTTP (other
  than `localhost`), consoles use SPICE or VNC and say why. See
  [deploy.md](deploy.md#https-certificate).
- **Clusters.** Consoles connect to the node the VM is on. Give the address of
  each node other than the one in `pve.url`:

  ```json
  "pve": { "url": "https://pve1:8006", "nodeAddresses": { "pve2": "10.0.0.12" } }
  ```

  Quicksand asks Proxmox for each node's certificate, so there's nothing to
  set up for that. Clusters haven't been tested yet.

Current versions of Firefox and Chrome have all that's needed.

## Sound

Slipstream and SPICE each have their own sound card in the VM, and a guest
plays to only one of them, usually SPICE's. If a Slipstream console is silent,
do one of these:

- **Linux guests**: run
  [`share-sound.sh`](../scripts/slipstream/share-sound.sh) as root in the
  template. PipeWire then plays to both cards, so SPICE keeps its sound.
- **Windows guests** (not tested yet): choose the other "High Definition Audio Device" as the
  output in the sound settings.
- **If nobody needs sound over SPICE**: remove its card with
  `qm set <vmid> --delete audio0`.

## Clipboard

| The VM has | Clipboard over Slipstream |
| --- | --- |
| The Quicksand agent | Shared through the agent, as for VNC (see [agent.md](agent.md)) |
| `clipboard=vnc` in its display settings, and `spice-vdagent` in the guest | Shared by Slipstream itself |
| Neither | Not shared. **Type text** in the side panel still works |

With the agent there's nothing to set up. For the second way:

```sh
qm set <vmid> --vga virtio,memory=64,clipboard=vnc
```

This takes the clipboard away from SPICE consoles, as Proxmox gives it to one
or the other. It also stops snapshots with memory and hibernating from working
on VMs with a machine version older than 10.1, so prefer the agent. Only text is
shared, up to 1 MiB.

## Resizing

With "Resize guest", a `virtio` display follows the browser window. On Windows
that needs a driver that supports it, or the Quicksand agent; see
[agent.md](agent.md#display-resolution).

## Settings

The console's side panel has a Slipstream section. Changes apply at once and
are remembered in the browser, for all VMs.

| Setting | | Default |
| --- | --- | --- |
| Highest frame rate | Auto follows your screen's refresh rate | Auto |
| Bandwidth limit | Auto follows the network between Quicksand and the node | Auto |
| Quality while moving | Lower needs less bandwidth | 75 |
| Perfectly sharp when still | Sends areas again without loss once they stop changing | On |

If *your* connection to Quicksand is slow, choose a bandwidth limit somewhat
below its speed: Auto can't see that part of the way. The Details section shows
the protocol in use, pictures per second and the data rate. The pin at the top
keeps the panel open while you work.

## Good to know

- **One viewer at a time.** Opening the console elsewhere takes the screen
  over; the first one says so, and doesn't take it back by itself.
- A lost connection is made again automatically, for about a minute.
- Encoding uses the node's CPU, only while someone watches a changing screen.

## If it doesn't work

| What you see | Reason |
| --- | --- |
| Slipstream is greyed out | The VM doesn't have it: `slip-proxmox status` on the node lists which do |
| "Can't reach Slipstream" | `slip-proxmox` isn't installed there, or UDP 47800 is blocked |
| "This virtual machine was started without…" | The VM wasn't fully stopped and started since it was turned on |
| "The Slipstream host's certificate isn't the expected one" | The VM is on another node: set `nodeAddresses` |
| It uses SPICE instead | Connection in the side panel gives the reason, such as a page without HTTPS |
| No sound | See [Sound](#sound) |

## Updating Slipstream

The client in the browser and the part of the server that connects to the node
come from the Slipstream repository
([documentation](https://andyjsmith.github.io/slipstream/technical/web/)). They
must speak the same protocol version as `slip-proxmox` on the nodes, which can
change with each 0.x release. To move to another release, change both, and
update the nodes:

```sh
go get github.com/andyjsmith/slipstream/bridge@vVERSION
cd web && npm install https://github.com/andyjsmith/slipstream/releases/download/vVERSION/slipstream-web-VERSION.tgz
```
