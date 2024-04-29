package proxmox

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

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
}

func New(opts ClientOptions) (*Client, error) {
	httpClient := http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: opts.IgnoreTLS},
		},
	}

	proxClient := proxmox.NewClient(
		opts.APIAddr,
		proxmox.WithHTTPClient(&httpClient),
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

	slog.Info("Connected to proxmox " + version.Version)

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
		HttpClient: &httpClient,
		ProxClient: proxClient,
	}, nil
}
