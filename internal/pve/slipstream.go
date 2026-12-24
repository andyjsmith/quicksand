package pve

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/andyjsmith/slipstream/bridge"
)

// nodeFingerprint returns the SHA-256 of the certificate a node's web
// interface uses, which Slipstream shows as well.
func (c *Client) nodeFingerprint(ctx context.Context, node string) (fp [sha256.Size]byte, err error) {
	var certs []struct {
		Filename    string `json:"filename"`
		Fingerprint string `json:"fingerprint"`
	}
	if err := c.do(ctx, http.MethodGet, "/nodes/"+node+"/certificates/info", nil, &certs); err != nil {
		return fp, err
	}
	// One put there on purpose goes before Proxmox's own.
	for _, name := range []string{"pveproxy-ssl.pem", "pve-ssl.pem"} {
		for _, cert := range certs {
			if cert.Filename != name {
				continue
			}
			raw, err := hex.DecodeString(strings.ReplaceAll(cert.Fingerprint, ":", ""))
			if err != nil || len(raw) != len(fp) {
				return fp, errors.New("pve: unusable certificate fingerprint")
			}
			return [sha256.Size]byte(raw), nil
		}
	}
	return fp, errors.New("pve: the node reports no certificate")
}

// nodeAddress is where a node is reached: where the config says, or else at
// the API's address. If that is another node, its certificate gives it away.
func (c *Client) nodeAddress(node string) string {
	if addr := c.nodes[node]; addr != "" {
		return addr
	}
	return c.base.Hostname()
}

// DialSlipstream connects to a guest's display through the Slipstream host on
// its node, and logs in there with the API token.
func (c *Client) DialSlipstream(ctx context.Context, node string, vmid int) (*bridge.Conn, error) {
	fp, err := c.nodeFingerprint(ctx, node)
	if err != nil {
		return nil, err
	}
	conn, err := bridge.Dial(ctx, bridge.Target{
		Addr:        net.JoinHostPort(c.nodeAddress(node), bridge.DefaultPort),
		Fingerprint: fp,
		Machine:     strconv.Itoa(vmid),
		User:        c.tokenID,
		Password:    c.tokenSecret,
	})
	if errors.Is(err, bridge.ErrWrongHost) {
		return nil, fmt.Errorf("%w In a cluster, check pve.nodeAddresses in Quicksand's config.", err)
	}
	return conn, err
}
