package proxmox

import (
	"context"
	"crypto/tls"
	"encoding/base32"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/luthermonson/go-proxmox"
)

type ClientOptions struct {
	APIAddr    string
	APITokenID string
	APISecret  string
	Node       string
	IgnoreTLS  bool
}

type Client struct {
	Options    ClientOptions
	HttpClient *http.Client
	ProxClient *proxmox.Client
	Node       *proxmox.Node
	Cluster    *proxmox.Cluster
}

type TaskType string

const (
	TaskTypeClone     TaskType = "qmclone"
	TaskTypeStop      TaskType = "qmstop"
	TaskTypeStart     TaskType = "qmstart"
	TaskTypeDestroy   TaskType = "qmdestroy"
	TaskTypeVzDump    TaskType = "vzdump"
	TaskTypeAptUpdate TaskType = "aptupdate"
	TaskTypeVncShell  TaskType = "vncshell"
)

const VMIdentifierPrefix = "QUICKSAND-"

var b32Encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// Base32ToUUID decodes a Base32 string to a UUID
func Base32ToUUID(s string) (uuid.UUID, error) {
	b, err := b32Encoding.DecodeString(s)
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.FromBytes(b)
}

// UUIDToBase32 encodes a UUID to a Base32 string
func UUIDToBase32(u uuid.UUID) string {
	return b32Encoding.EncodeToString(u[:])
}

// IDToVMName converts a UUID to the Proxmox name for the VM
func IDToVMName(id uuid.UUID) string {
	return VMIdentifierPrefix + UUIDToBase32(id)
}

// VMNameToID converts a Proxmox VM name to its UUID
func VMNameToID(name string) (uuid.UUID, error) {
	id := strings.TrimPrefix(name, VMIdentifierPrefix)
	if len(id) == len(VMIdentifierPrefix) {
		return uuid.Nil, errors.New("VM name does not contain prefix")
	}
	return Base32ToUUID(id)
}

/*
Upid is the Proxmox task UPID

Example: UPID:violet:0010CB15:01AA47C8:66400F20:vncproxy:101:root@pam:
*/
type Upid struct {
	Node      string   // Proxmox node name
	Pid       int64    // Process ID
	Pstart    int64    // Relative timestamp of start
	StartTime int64    // Unix timestamp of start
	Type      TaskType // Task type
	Id        string   // ID associated with task, usually VMID
	User      string   // User that initiated the task
}

func ParseUpid(upid string) (*Upid, error) {
	parts := strings.Split(upid, ":")

	if len(parts) != 9 {
		return nil, errors.New("invalid UPID, not 9 parts")
	}

	pid, err := strconv.ParseInt(parts[2], 16, 64)
	if err != nil {
		return nil, errors.New("invalid UPID, pid not a number")
	}
	pstart, err := strconv.ParseInt(parts[3], 16, 64)
	if err != nil {
		return nil, errors.New("invalid UPID, pstart not a number")
	}
	starttime, err := strconv.ParseInt(parts[4], 16, 64)
	if err != nil {
		return nil, errors.New("invalid UPID, starttime not a number")
	}

	return &Upid{
		Node:      parts[1],
		Pid:       pid,
		Pstart:    pstart,
		StartTime: starttime,
		Type:      TaskType(parts[5]),
		Id:        parts[6],
		User:      parts[7],
	}, nil
}

func New(opts ClientOptions) (*Client, error) {
	httpClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: opts.IgnoreTLS},
		},
	}

	proxClient := proxmox.NewClient(
		opts.APIAddr,
		proxmox.WithHTTPClient(httpClient),
		proxmox.WithAPIToken(opts.APITokenID, opts.APISecret),
	)

	version, err := proxClient.Version(context.Background())
	if err != nil {
		if errors.Is(err, proxmox.ErrNotAuthorized) {
			slog.Error("Not authorized")
			return nil, err
		}
		return nil, err
	}

	slog.Debug("Connected to proxmox " + version.Version)

	cluster, err := proxClient.Cluster(context.Background())
	if err != nil {
		return nil, err
	}

	node, err := proxClient.Node(context.Background(), opts.Node)
	if err != nil {
		return nil, errors.New("failed to get requested node '" + opts.Node + "'")
	}

	slog.Info("Retrieved node: " + node.Name)
	slog.Info("Uptime", slog.Uint64("days", node.Uptime/60/60/24))
	slog.Info(strconv.FormatFloat(float64(node.Memory.Used*100)/float64(node.Memory.Total), 'f', 1, 64) + "% memory usage")

	vms, err := node.VirtualMachines(context.Background())
	if err != nil {
		panic(err)
	}

	slog.Info("Found " + strconv.Itoa(len(vms)) + " VMs")

	for _, vm := range vms {
		slog.Debug("  ", slog.String("name", vm.Name), slog.String("status", vm.Status), slog.Bool("templ", bool(vm.Template)))
	}

	return &Client{
		Options:    opts,
		HttpClient: httpClient,
		ProxClient: proxClient,
		Node:       node,
		Cluster:    cluster,
	}, nil
}

// GetVMByUUID finds a VM in Proxmox by its UUID
func (c *Client) GetVMByUUID(id uuid.UUID) (*proxmox.VirtualMachine, error) {
	vms, err := c.Node.VirtualMachines(context.Background())
	if err != nil {
		return nil, err
	}

	name := IDToVMName(id)

	var vm *proxmox.VirtualMachine
	for _, v := range vms {
		if v.Name == name {
			vm = v
		}
	}
	if vm == nil {
		return nil, errors.New("VM " + name + " not found")
	}

	return vm, nil
}

// Clone creates a new VM from an existing VM
func (c *Client) Clone(vm *proxmox.VirtualMachine, id uuid.UUID) (vmid int, task *proxmox.Task, err error) {
	nextid, err := c.Cluster.NextID(context.Background())
	if err != nil {
		return 0, nil, err
	}
	_, task, err = vm.Clone(context.Background(), &proxmox.VirtualMachineCloneOptions{Full: 0, NewID: nextid, Name: IDToVMName(id)})
	return nextid, task, err
}

func (c *Client) TaskStatus(id string) (*proxmox.Task, error) {
	task := proxmox.NewTask(proxmox.UPID(id), c.ProxClient)
	if task == nil {
		return nil, errors.New("failed to create task")
	}

	err := task.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	return task, nil
}

// Tasks returns all tasks for the Proxmox node, up to limit
func (c *Client) Tasks(limit uint) ([]*proxmox.Task, error) {
	var tasks []*proxmox.Task
	err := c.ProxClient.Get(context.Background(), fmt.Sprintf("/nodes/%s/tasks?source=all&limit=%d", c.Node.Name, 100), &tasks)
	if err != nil {
		return nil, err
	}

	for _, t := range tasks {
		if t.Status == "OK" {
			t.IsCompleted = true
			t.IsRunning = false
			t.IsSuccessful = true
			t.IsFailed = false
		} else if t.Status == "RUNNING" {
			t.IsCompleted = false
			t.IsRunning = true
			t.IsSuccessful = false
			t.IsFailed = false
		} else {
			t.IsCompleted = true
			t.IsRunning = false
			t.IsSuccessful = false
			t.IsFailed = true
		}
	}
	return tasks, err
}

func (c *Client) DeleteVM(id uuid.UUID) (*proxmox.Task, error) {
	vm, err := c.GetVMByUUID(id)
	if err != nil {
		return nil, err
	}

	if vm.Template {
		return nil, errors.New("cannot delete a template")
	}

	slog.Info("Deleting VM: " + vm.Name + " (VMID " + strconv.Itoa(int(vm.VMID)) + ")")
	task, err := vm.Delete(context.Background())
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (c *Client) StartVM(id uuid.UUID) (*proxmox.Task, error) {
	vm, err := c.GetVMByUUID(id)
	if err != nil {
		return nil, err
	}

	if vm.Template {
		return nil, errors.New("cannot start a template")
	}

	var task *proxmox.Task
	if vm.IsPaused() {
		slog.Info("Resuming VM: " + vm.Name + " (VMID " + strconv.Itoa(int(vm.VMID)) + ")")
		task, err = vm.Resume(context.Background())
	} else {
		slog.Info("Starting VM: " + vm.Name + " (VMID " + strconv.Itoa(int(vm.VMID)) + ")")
		task, err = vm.Start(context.Background())
	}
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (c *Client) StopVM(id uuid.UUID) (*proxmox.Task, error) {
	vm, err := c.GetVMByUUID(id)
	if err != nil {
		return nil, err
	}

	if vm.Template {
		return nil, errors.New("cannot stop a template")
	}

	slog.Info("Stopping VM: " + vm.Name + " (VMID " + strconv.Itoa(int(vm.VMID)) + ")")
	task, err := vm.Stop(context.Background())
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (c *Client) RestartVM(id uuid.UUID) (*proxmox.Task, error) {
	vm, err := c.GetVMByUUID(id)
	if err != nil {
		return nil, err
	}

	if vm.Template {
		return nil, errors.New("cannot restart a template")
	}

	slog.Info("Restarting VM: " + vm.Name + " (VMID " + strconv.Itoa(int(vm.VMID)) + ")")
	task, err := vm.Reset(context.Background())
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (c *Client) SuspendVM(id uuid.UUID) (*proxmox.Task, error) {
	vm, err := c.GetVMByUUID(id)
	if err != nil {
		return nil, err
	}

	if vm.Template {
		return nil, errors.New("cannot suspend a template")
	}

	slog.Info("Suspending VM: " + vm.Name + " (VMID " + strconv.Itoa(int(vm.VMID)) + ")")
	task, err := vm.Pause(context.Background())
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (c *Client) GetIPAddressForDeployment(id uuid.UUID, iface string) (string, error) {
	vm, err := c.GetVMByUUID(id)
	if err != nil {
		return "", err
	}

	iFaces, err := vm.AgentGetNetworkIFaces(context.Background())
	if err != nil {
		return "", err
	}

	for _, i := range iFaces {
		if i.Name == iface {
			for _, ip := range i.IPAddresses {
				if ip.IPAddressType == "ipv4" {
					return ip.IPAddress, nil
				}
			}

			return "", errors.New("no IPv4 address found")
		}
	}

	return "", errors.New("interface not found")
}

func (c *Client) UpdateVMConfig(id uuid.UUID, newName string, value interface{}) error {
	vm, err := c.GetVMByUUID(id)
	if err != nil {
		return err
	}

	_, err = vm.Config(context.Background(), proxmox.VirtualMachineOption{
		Name:  newName,
		Value: value,
	})
	if err != nil {
		return err
	}

	return nil
}
