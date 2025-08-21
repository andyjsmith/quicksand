package api

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/andyjsmith/quicksand/internal/config"
	"github.com/go-chi/render"
)

type ProxmoxInterface struct {
	Iface    string `json:"iface"`
	Type     string `json:"type"`
	Active   bool   `json:"active"`
	Comments string `json:"comments"`
	Ipv4     string `json:"ipv4"`
	Ipv6     string `json:"ipv6"`
}

func (api *API) GetAvailableInterfaces(w http.ResponseWriter, r *http.Request) {
	networks, err := api.ProxClient.Node.Networks(r.Context(), "any_bridge")

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get networks from proxmox")
		return
	}

	ifaceType := r.URL.Query().Get("type")
	var d []ProxmoxInterface
	for _, network := range networks {
		if ifaceType == "" ||
			ifaceType == network.Type ||
			(ifaceType == "any_bridge" && (network.Type == "bridge" || network.Type == "vnet")) {
			d = append(d, ProxmoxInterface{
				Iface:    network.Iface,
				Type:     network.Type,
				Active:   network.Active == 1,
				Comments: network.Comments,
				Ipv4:     network.CIDR,
				Ipv6:     network.CIDR6,
			})
		}
	}

	sort.Slice(d, func(i, j int) bool { return d[i].Iface < d[j].Iface })

	render.JSON(w, r, d)
}

type CustomNetworkResp struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Bridge  string `json:"-"`
	Enabled bool   `json:"enabled"`
}

type NetworksResp struct {
	Internet bool                `json:"internet"`
	Isolated bool                `json:"isolated"`
	Custom   []CustomNetworkResp `json:"custom"`
}

func (api *API) GetNetworks(w http.ResponseWriter, r *http.Request) {
	customNetworks := config.Get().Networks.Custom
	customNetworksResp := make([]CustomNetworkResp, len(customNetworks))
	for i := range customNetworks {
		customNetworksResp[i] = CustomNetworkResp(customNetworks[i])
	}

	networks := NetworksResp{
		Internet: true,
		Isolated: true,
		Custom:   customNetworksResp,
	}

	render.JSON(w, r, networks)
}

// ValidateNetwork ensures a network name is valid.
// Possible values for network are "internet", "isolated", or a UUID corresponding to a custom network
func (api *API) ValidateNetwork(id string) bool {
	if (id == "internet") || (id == "isolated") {
		return true
	}

	for _, v := range config.Get().Networks.Custom {
		if v.ID == id {
			return true
		}
	}

	return false
}

// GetNetworksAdmin returns the network configuration for all networks.
func (api *API) GetNetworksAdmin(w http.ResponseWriter, r *http.Request) {
	cfg := config.Get()
	render.JSON(w, r, cfg.Networks)
}

// UpdateNetworksAdmin updates and saves the network config.
func (api *API) UpdateNetworksAdmin(w http.ResponseWriter, r *http.Request) {
	cfg := config.Get()

	err := render.DecodeJSON(r.Body, &cfg.Networks)
	if err != nil {
		http.Error(w, fmt.Sprintf("%v", err), http.StatusBadRequest)
		return
	}

	config.Set(&cfg)
	render.JSON(w, r, cfg.Networks)
}
