package api

import (
	"net/http"
	"sort"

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

	d := []ProxmoxInterface{}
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
