package serverObj

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/v2rayA/v2rayA/kernel/coreObj"
)

func init() {
	FromLinkRegister("trojan", NewTrojan)
	FromLinkRegister("trojan-go", NewTrojan)
	EmptyRegister("trojan", func() (ServerObj, error) {
		return new(Trojan), nil
	})
	EmptyRegister("trojan-go", func() (ServerObj, error) {
		return new(Trojan), nil
	})
}

type Trojan struct {
	Name                 string `json:"name"`
	Server               string `json:"server"`
	Port                 int    `json:"port"`
	Password             string `json:"password"`
	Sni                  string `json:"sni"`
	Type                 string `json:"type"`
	Encryption           string `json:"encryption"`
	Host                 string `json:"host"`
	Path                 string `json:"path"`
	XHTTPMode            string `json:"xhttpMode,omitempty"`
	XHTTPExtra           string `json:"xhttpExtra,omitempty"`
	ServiceName          string `json:"serviceName"`
	Alpn                 string `json:"alpn,omitempty"`
	PinnedPeerCertSha256 string `json:"pinnedPeerCertSha256,omitempty"`
	VerifyPeerCertByName string `json:"verifyPeerCertByName,omitempty"`
	Protocol             string `json:"protocol"`
	Backend              string `json:"backend,omitempty"` // "" (follow system), "daeuniverse", "v2ray"
}

func NewTrojan(link string) (ServerObj, error) {
	return ParseTrojanURL(link)
}

func ParseTrojanURL(u string) (data *Trojan, err error) {
	//trojan://password@server:port#escape(remarks)
	t, err := url.Parse(u)
	if err != nil {
		return nil, fmt.Errorf("%w: trojan link is not a valid URL; expected trojan://password@host:port", ErrInvalidParameter)
	}
	if t.User == nil || t.User.Username() == "" {
		return nil, fmt.Errorf("%w: trojan link is missing a password; expected trojan://password@host:port", ErrInvalidParameter)
	}
	sni := t.Query().Get("peer")
	if sni == "" {
		sni = t.Query().Get("sni")
	}
	if sni == "" {
		sni = t.Hostname()
	}

	port, err := strconv.Atoi(t.Port())
	if err != nil {
		return nil, fmt.Errorf("%w: trojan link for %q has a missing or invalid port; expected trojan://password@host:port", ErrInvalidParameter, t.Hostname())
	}
	data = &Trojan{
		Name:                 t.Fragment,
		Server:               t.Hostname(),
		Port:                 port,
		Password:             t.User.Username(),
		Sni:                  sni,
		Alpn:                 t.Query().Get("alpn"),
		Type:                 t.Query().Get("type"),
		Host:                 t.Query().Get("host"),
		Path:                 t.Query().Get("path"),
		ServiceName:          t.Query().Get("serviceName"),
		PinnedPeerCertSha256: t.Query().Get("pinnedPeerCertSha256"),
		VerifyPeerCertByName: t.Query().Get("verifyPeerCertByName"),
		Protocol:             "trojan",
		Backend:              t.Query().Get("v2raya-backend"),
	}
	if t.Scheme == "trojan-go" {
		data.Protocol = "trojan-go"
		data.Encryption = t.Query().Get("encryption")
	}
	switch strings.ToLower(data.Type) {
	case "xhttp", "splithttp":
		data.XHTTPExtra = t.Query().Get("extra")
		data.XHTTPMode = t.Query().Get("xhttpMode")
		if data.XHTTPMode == "" {
			data.XHTTPMode = t.Query().Get("mode")
		}
	}
	return data, nil
}

func (t *Trojan) GetBackend() string {
	return t.Backend
}

func (t *Trojan) ConfigurationMC(info PriorInfo) (c Configuration, err error) {
	trojanServer := coreObj.Server{
		Address:  t.Server,
		Port:     t.Port,
		Password: t.Password,
	}
	pins, err := coreObj.PinnedPeerCertSha256Hex(t.PinnedPeerCertSha256)
	if err != nil {
		return Configuration{}, err
	}
	tlsSettings := &coreObj.TLSSettings{
		ServerName:           t.Sni,
		PinnedPeerCertSha256: pins,
		VerifyPeerCertByName: t.VerifyPeerCertByName,
	}
	if t.Alpn != "" {
		tlsSettings.Alpn = strings.Split(t.Alpn, ",")
	}
	streamSettings := &coreObj.StreamSettings{
		Security:    "tls",
		TLSSettings: tlsSettings,
	}
	switch strings.ToLower(t.Type) {
	case "grpc":
		streamSettings.Network = "grpc"
		streamSettings.GrpcSettings = &coreObj.GrpcSettings{ServiceName: t.ServiceName}
	case "ws", "websocket":
		streamSettings.Network = "ws"
		streamSettings.WsSettings = &coreObj.WsSettings{
			Path:    t.Path,
			Headers: coreObj.Headers{Host: t.Host},
		}
	case "httpupgrade":
		streamSettings.Network = "httpupgrade"
		streamSettings.HTTPUpgrade = &coreObj.HTTPUpgrade{Host: t.Host, Path: t.Path}
	case "xhttp", "splithttp":
		// Reuse the VLESS builder, which already maps extra to core settings.
		v := &V2Ray{Protocol: "vless", Net: "xhttp", Host: t.Host, Path: t.Path, XHTTPMode: t.XHTTPMode}
		apply3XuiXHTTPParams(v, url.Values{"extra": {t.XHTTPExtra}})
		xhttp, err := v.Configuration(PriorInfo{})
		if err != nil {
			return Configuration{}, err
		}
		streamSettings.Network = "xhttp"
		streamSettings.XHTTPSettings = xhttp.CoreOutbound.StreamSettings.XHTTPSettings
	case "", "none", "tcp", "raw", "original":
		// TCP is the default. Trojan-Go calls it "original".
	default:
		return Configuration{}, fmt.Errorf("unexpected transport type: %v", t.Type)
	}
	return Configuration{
		CoreOutbound: coreObj.OutboundObject{
			Tag:      info.Tag,
			Protocol: "trojan",
			Settings: coreObj.Settings{
				Servers: []coreObj.Server{trojanServer},
			},
			StreamSettings: streamSettings,
		},
		UDPSupport: false,
	}, nil
}

func (t *Trojan) ConfigurationMT(info PriorInfo) (c Configuration, err error) {
	c, err = t.ConfigurationMC(info)
	if err != nil {
		return c, err
	}
	// Xray core supports UDP over Trojan
	c.UDPSupport = true
	return c, nil
}

func (t *Trojan) Configuration(info PriorInfo) (c Configuration, err error) {
	return t.ConfigurationMT(info)
}

func (t *Trojan) ExportToURL() string {

	u := &url.URL{
		Scheme:   "trojan",
		User:     url.User(t.Password),
		Host:     net.JoinHostPort(t.Server, strconv.Itoa(t.Port)),
		Fragment: t.Name,
	}

	query := u.Query()
	setValue(&query, "type", t.Type)

	net := strings.ToLower(t.Type)

	switch net {
	case "xhttp", "splithttp":
		setValue(&query, "mode", t.XHTTPMode)
		setValue(&query, "extra", t.XHTTPExtra)
		fallthrough
	case "websocket", "ws", "http", "h2", "httpupgrade":
		setValue(&query, "path", t.Path)
		setValue(&query, "host", t.Host)
	case "mkcp", "kcp":
		setValue(&query, "headerType", t.Type)
		setValue(&query, "seed", t.Path)
	case "tcp":
		setValue(&query, "headerType", t.Type)
		setValue(&query, "host", t.Host)
		setValue(&query, "path", t.Path)
	case "grpc":
		setValue(&query, "serviceName", t.ServiceName)
	}

	setValue(&query, "pinnedPeerCertSha256", t.PinnedPeerCertSha256)
	setValue(&query, "verifyPeerCertByName", t.VerifyPeerCertByName)
	setValue(&query, "sni", t.Sni)

	if t.Protocol == "trojan-go" {
		u.Scheme = "trojan-go"
		setValue(&query, "host", t.Host)
		setValue(&query, "encryption", t.Encryption)
		setValue(&query, "type", t.Type)
		setValue(&query, "path", t.Path)
		setValue(&query, "serviceName", t.ServiceName)
	}
	if t.Backend != "" {
		query.Set("v2raya-backend", t.Backend)
	}
	u.RawQuery = query.Encode()
	return u.String()
}

func (t *Trojan) NeedPluginPort() bool {
	return false
}

func (t *Trojan) ProtoToShow() string {
	if t.Protocol == "trojan" {
		return t.Protocol
	}
	if t.Encryption == "" {
		return fmt.Sprintf("%v(%v)", t.Protocol, t.Type)
	}
	return fmt.Sprintf("%v(%v+%v)", t.Protocol, t.Type, strings.Split(t.Encryption, ";")[0])
}

func (t *Trojan) GetProtocol() string {
	return t.Protocol
}

func (t *Trojan) GetHostname() string {
	return t.Server
}

func (t *Trojan) GetPort() int {
	return t.Port
}

func (t *Trojan) GetName() string {
	return t.Name
}

func (t *Trojan) SetName(name string) {
	t.Name = name
}
