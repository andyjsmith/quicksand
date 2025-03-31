package api

import (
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
	networks, err := api.ProxClient.Node.Networks(r.Context())

	if err != nil {
		ErrorResponse(w, r, err, http.StatusInternalServerError, "Failed to get networks from proxmox")
		return
	}

	var d []ProxmoxInterface
	for _, network := range networks {
		if r.URL.Query().Has("type") && network.Type != r.URL.Query().Get("type") {
			continue
		}
		d = append(d, ProxmoxInterface{
			Iface:    network.Iface,
			Type:     network.Type,
			Active:   network.Active == 1,
			Comments: network.Comments,
			Ipv4:     network.CIDR,
			Ipv6:     network.CIDR6,
		})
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
	Warp     bool                `json:"warp"`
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
		Warp:     true,
		Custom:   customNetworksResp,
	}

	render.JSON(w, r, networks)
}

// ValidateNetwork ensures a network name is valid.
// Possible values for network are "internet", "isolated", "warp", or a UUID corresponding to a custom network
func (api *API) ValidateNetwork(id string) bool {
	if (id == "internet") || (id == "isolated") || (id == "warp") {
		return true
	}

	for _, v := range config.Get().Networks.Custom {
		if v.ID == id {
			return true
		}
	}

	return false
}
