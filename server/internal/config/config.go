package config

type AppConfig struct {
	ListenAddr  string
	ProxmoxAPI  string
	ProxmoxNode string
	TokenID     string
	Secret      string
	GuacdAddr   string
}
