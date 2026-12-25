package serverObj

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/v2rayA/v2rayA/kernel/coreObj"
)

func TestParseSip003PrependsSlashToPath(t *testing.T) {
	if got := ParseSip003Opts("obfs-uri=abc").Path; got != "/abc" {
		t.Fatalf("path = %q, want /abc", got)
	}
}

func TestParseSSURLAcceptsPluginWithoutOptions(t *testing.T) {
	u := &url.URL{
		Scheme: "ss",
		User:   url.User(base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:secret"))),
		Host:   "example.com:8388",
	}
	query := u.Query()
	query.Set("plugin", "v2ray-plugin")
	u.RawQuery = query.Encode()
	server, err := ParseSSURL(u.String())
	if err != nil {
		t.Fatal(err)
	}
	if server.Plugin.Name != "v2ray-plugin" {
		t.Fatalf("plugin = %+v", server.Plugin)
	}
}

func TestParseVlessURLRejectsMissingOrInvalidPort(t *testing.T) {
	for _, link := range []string{"vless://uuid@host", "vless://uuid@host:abc"} {
		t.Run(link, func(t *testing.T) {
			if _, err := ParseVlessURL(link); err == nil {
				t.Fatalf("ParseVlessURL(%q) succeeded", link)
			}
		})
	}
}

func TestParseVmessURLRejectsMissingOrInvalidPort(t *testing.T) {
	for _, port := range []string{"", "abc"} {
		t.Run(port, func(t *testing.T) {
			payload, err := json.Marshal(map[string]string{"add": "host", "port": port, "id": "uuid"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ParseVmessURL("vmess://" + base64.StdEncoding.EncodeToString(payload)); err == nil {
				t.Fatalf("VMess JSON with port %q succeeded", port)
			}
		})
	}
}

func TestHTTPConfigurationUsesNativeOutbound(t *testing.T) {
	obj, err := ParseHttpURL("http://user:pass@1.2.3.4:8080")
	if err != nil {
		t.Fatal(err)
	}
	config, err := obj.Configuration(PriorInfo{Tag: "proxy", PluginPort: 12345})
	if err != nil {
		t.Fatal(err)
	}
	servers, ok := config.CoreOutbound.Settings.Servers.([]coreObj.Server)
	if !ok || len(servers) != 1 {
		t.Fatalf("servers = %#v", config.CoreOutbound.Settings.Servers)
	}
	if config.CoreOutbound.Protocol != "http" || servers[0].Address != "1.2.3.4" || servers[0].Port != 8080 || len(servers[0].Users) != 1 || servers[0].Users[0].User != "user" || servers[0].Users[0].Pass != "pass" {
		t.Fatalf("configuration = %+v", config)
	}
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "127.0.0.1") {
		t.Fatalf("configuration still uses plugin loopback: %s", raw)
	}
	if obj.NeedPluginPort() {
		t.Fatal("native HTTP outbound requested a plugin port")
	}
}

func TestHTTPSConfigurationUsesTLS(t *testing.T) {
	obj, err := ParseHttpURL("https://proxy.example:8443")
	if err != nil {
		t.Fatal(err)
	}
	config, err := obj.Configuration(PriorInfo{Tag: "proxy"})
	if err != nil {
		t.Fatal(err)
	}
	stream := config.CoreOutbound.StreamSettings
	if stream == nil || stream.Security != "tls" || stream.TLSSettings == nil || stream.TLSSettings.ServerName != obj.Server {
		t.Fatalf("stream settings = %+v", stream)
	}
}

func TestSSRLinksAreRefusedAndStoredNodesStayUnsupported(t *testing.T) {
	if _, err := NewFromLink("ssr", "ssr://ZXhhbXBsZS5jb206ODM4ODpvcmlnaW46YWVzLTI1Ni1jZmI6cGxhaW46YzJWamNtVjA"); err == nil || !strings.Contains(err.Error(), "not supported") {
		t.Fatalf("ssr link import error = %v", err)
	}
	stored, err := New("shadowsocksr")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stored.Configuration(PriorInfo{}); err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("stored SSR node configuration error = %v", err)
	}
}

func TestParseSSURLUserinfo(t *testing.T) {
	const (
		cipher   = "aes-256-gcm"
		password = "丿x"
	)
	credentials := []byte(cipher + ":" + password)
	standard := base64.StdEncoding.EncodeToString(credentials)
	if !strings.Contains(standard, "/") {
		t.Fatalf("standard base64 credential %q does not contain /", standard)
	}
	for _, tc := range []struct {
		name     string
		userinfo string
	}{
		{"standard padded", standard},
		{"standard unpadded", strings.TrimRight(standard, "=")},
		{"URL-safe padded", base64.URLEncoding.EncodeToString(credentials)},
		{"URL-safe unpadded", strings.TrimRight(base64.URLEncoding.EncodeToString(credentials), "=")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			link := (&url.URL{
				Scheme:   "ss",
				User:     url.User(tc.userinfo),
				Host:     "example.com:8388",
				Fragment: "standard",
			}).String()
			got, err := ParseSSURL(link)
			if err != nil {
				t.Fatal(err)
			}
			if got.Cipher != cipher || got.Password != password || got.Server != "example.com" || got.Port != 8388 || got.Name != "standard" {
				t.Fatalf("got %#v", got)
			}
		})
	}

	got, err := ParseSSURL("ss://aes-256-gcm:plain@example.com:8388")
	if err != nil {
		t.Fatal(err)
	}
	if got.Cipher != "aes-256-gcm" || got.Password != "plain" {
		t.Fatalf("raw userinfo parsed as %#v", got)
	}
}

func TestShadowsocksURLRoundTripChinesePassword(t *testing.T) {
	original := &Shadowsocks{
		Cipher:   "aes-256-gcm",
		Password: "密码",
		Server:   "example.com",
		Port:     8388,
		Name:     "测试",
	}
	got, err := ParseSSURL(original.ExportToURL())
	if err != nil {
		t.Fatal(err)
	}
	if got.Cipher != original.Cipher || got.Password != original.Password || got.Server != original.Server || got.Port != original.Port || got.Name != original.Name {
		t.Fatalf("got %#v", got)
	}
}

func TestParseSocksURLDefaultPort(t *testing.T) {
	got, err := ParseSocksURL("socks5://example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got.Protocol != "socks5" || got.Server != "example.com" || got.Port != 1080 {
		t.Fatalf("got %#v", got)
	}

	for _, bad := range []string{"socks5://", "socks5://user:pass@"} {
		if _, err := ParseSocksURL(bad); err == nil {
			t.Errorf("%s should be rejected", bad)
		}
	}
}

func TestVlessURLRoundTrip(t *testing.T) {
	original := &V2Ray{
		Ps:                  "name",
		Add:                 "example.com",
		Port:                "443",
		ID:                  "id /: 密",
		Net:                 "grpc",
		Path:                "service",
		TLS:                 "none",
		MultiMode:           "gun",
		IdleTimeout:         "30",
		HealthCheckTimeout:  "5",
		PermitWithoutStream: "true",
		InitialWindowsSize:  "65535",
		Protocol:            "vless",
	}
	link := original.ExportToURL()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	if u.User == nil || u.User.String() != url.User(original.ID).String() {
		t.Fatalf("VLESS ID is not encoded once in %q", link)
	}
	for key, want := range map[string]string{
		"serviceName":         original.Path,
		"multiMode":           original.MultiMode,
		"idleTimeout":         original.IdleTimeout,
		"healthCheckTimeout":  original.HealthCheckTimeout,
		"permitWithoutStream": original.PermitWithoutStream,
		"initialWindowsSize":  original.InitialWindowsSize,
	} {
		if got := u.Query().Get(key); got != want {
			t.Errorf("%s: got %q, want %q", key, got, want)
		}
	}
	got, err := ParseVlessURL(link)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != original.ID || got.Path != original.Path || got.MultiMode != original.MultiMode || got.IdleTimeout != original.IdleTimeout || got.HealthCheckTimeout != original.HealthCheckTimeout || got.PermitWithoutStream != original.PermitWithoutStream || got.InitialWindowsSize != original.InitialWindowsSize {
		t.Fatalf("got %#v", got)
	}
}

// A share link must carry base64 a strict decoder accepts: the exporters used
// to trim a single "=" from a value that needed two.
func TestExportedBase64IsUnpadded(t *testing.T) {
	ss := &Shadowsocks{Cipher: "aes-128-gcm", Password: "test", Server: "1.2.3.4", Port: 8388, Name: "n"}
	link := ss.ExportToURL()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatalf("%s: %v", link, err)
	}
	userinfo := u.User.Username()
	if strings.Contains(userinfo, "=") {
		t.Errorf("shadowsocks userinfo %q still carries padding", userinfo)
	}
	if _, err := base64.RawURLEncoding.DecodeString(userinfo); err != nil {
		t.Errorf("shadowsocks userinfo %q is not valid unpadded base64: %v", userinfo, err)
	}
	back, err := ParseSSURL(link)
	if err != nil {
		t.Fatalf("%s: %v", link, err)
	}
	if back.Password != ss.Password || back.Cipher != ss.Cipher {
		t.Errorf("round trip changed the credentials: %q/%q", back.Cipher, back.Password)
	}
}

func TestDegenerateLinksDoNotPanic(t *testing.T) {
	for _, link := range []string{"ss:", "ss:x", "vmess:", "vmess:x", "ssr:", "trojan:", "vless:"} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("%q panicked: %v", link, r)
				}
			}()
			scheme := link[:strings.Index(link, ":")]
			if _, err := NewFromLink(scheme, link); err == nil {
				t.Fatalf("%q parsed", link)
			}
		}()
	}
}

func TestVlessRawTransportIsTCP(t *testing.T) {
	obj, err := NewFromLink("vless", "vless://b831381d-6324-4d53-ad4f-8cda48b30811@1.2.3.4:443?type=raw&security=reality&sni=example.com&pbk=key&fp=chrome#raw")
	if err != nil {
		t.Fatal(err)
	}
	c, err := obj.Configuration(PriorInfo{Tag: "t"})
	if err != nil {
		t.Fatalf("raw transport rejected: %v", err)
	}
	if c.CoreOutbound.StreamSettings == nil || c.CoreOutbound.StreamSettings.Network != "tcp" {
		t.Fatalf("stream settings = %+v", c.CoreOutbound.StreamSettings)
	}
}

func TestVlessEncryptionAndPqvReachConfigAndRoundTrip(t *testing.T) {
	enc := "mlkem768x25519plus.native.0rtt.AAAA"
	link := "vless://b831381d-6324-4d53-ad4f-8cda48b30811@1.2.3.4:443?type=tcp&security=reality&sni=example.com&pbk=key&pqv=VERIFY&fp=chrome&encryption=" + enc + "#n"
	obj, err := NewFromLink("vless", link)
	if err != nil {
		t.Fatal(err)
	}
	c, err := obj.Configuration(PriorInfo{Tag: "t"})
	if err != nil {
		t.Fatal(err)
	}
	vnext := c.CoreOutbound.Settings.Vnext.([]coreObj.Vnext)
	if got := vnext[0].Users[0].Encryption; got != enc {
		t.Fatalf("encryption = %q", got)
	}
	if got := c.CoreOutbound.StreamSettings.RealitySettings.Mldsa65Verify; got != "VERIFY" {
		t.Fatalf("mldsa65Verify = %q", got)
	}
	again, err := ParseVlessURL(obj.ExportToURL())
	if err != nil || again.Encryption != enc || again.Mldsa65Verify != "VERIFY" {
		t.Fatalf("round trip: %+v err=%v", again, err)
	}
}

func TestVlessTCPFinalMaskSurvivesImportStorageAndExport(t *testing.T) {
	const fm = `{"tcp":[{"type":"header-custom","settings":{"clients":[[{"type":"hex","packet":"01020304"}]],"servers":[[{"type":"array","packet":[5,6,7,8]}]]}}]}`
	for _, network := range []string{"tcp", "raw"} {
		link := "vless://b831381d-6324-4d53-ad4f-8cda48b30811@example.com:443?type=" + network + "&fm=" + url.QueryEscape(fm)
		obj, err := NewFromLink("vless", link)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(obj)
		if err != nil {
			t.Fatal(err)
		}
		var stored V2Ray
		if err := json.Unmarshal(raw, &stored); err != nil {
			t.Fatal(err)
		}
		cfg, err := stored.Configuration(PriorInfo{Tag: "proxy"})
		if err != nil {
			t.Fatal(err)
		}
		stream, err := json.Marshal(cfg.CoreOutbound.StreamSettings)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(stream), `"finalmask":`+fm) {
			t.Errorf("%s stream settings lost fm: %s", network, stream)
		}
		exported, err := url.Parse(stored.ExportToURL())
		if err != nil {
			t.Fatal(err)
		}
		if got := exported.Query().Get("fm"); got != fm {
			t.Errorf("%s exported fm = %q, want %q", network, got, fm)
		}
	}
}

func TestVlessRejectsMalformedTCPFinalMask(t *testing.T) {
	for _, fm := range []string{`{`, `null`, `{"tcp":{}}`, `{"tcp":[{}]}`, `{"tcp":[{"type":"header-custom","settings":42}]}`} {
		if _, err := ParseVlessURL("vless://uuid@example.com:443?fm=" + url.QueryEscape(fm)); err == nil {
			t.Errorf("accepted malformed fm %q", fm)
		}
	}
}

func TestVlessTCPFinalMaskScope(t *testing.T) {
	for _, tc := range []struct{ network, fm string }{
		{"ws", `{"tcp":[{"type":"header-custom"}]}`},
		{"tcp", `{"udp":[{"type":"header-custom"}]}`},
	} {
		node, err := ParseVlessURL("vless://uuid@example.com:443?type=" + tc.network + "&fm=" + url.QueryEscape(tc.fm))
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := node.Configuration(PriorInfo{Tag: "proxy"})
		if err != nil || cfg.CoreOutbound.StreamSettings.FinalMask != nil {
			t.Fatalf("unexpected mask for %s %s: %+v, %v", tc.network, tc.fm, cfg, err)
		}
	}
}

func TestVlessECHSurvivesImportStorageAndExport(t *testing.T) {
	const ech = "AAH+/w=="
	q := url.Values{"type": {"xhttp"}, "security": {"tls"}, "sni": {"example.com"}, "ech": {ech}}
	obj, err := ParseVlessURL("vless://b831381d-6324-4d53-ad4f-8cda48b30811@example.com:443?" + q.Encode())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(obj)
	if err != nil {
		t.Fatal(err)
	}
	var stored V2Ray
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	cfg, err := stored.Configuration(PriorInfo{Tag: "proxy"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err = json.Marshal(cfg.CoreOutbound.StreamSettings.TLSSettings)
	if err != nil {
		t.Fatal(err)
	}
	var tls map[string]interface{}
	if err := json.Unmarshal(raw, &tls); err != nil {
		t.Fatal(err)
	}
	if tls["echConfigList"] != ech {
		t.Errorf("generated echConfigList = %v, want %q", tls["echConfigList"], ech)
	}
	exported, err := url.Parse(stored.ExportToURL())
	if err != nil {
		t.Fatal(err)
	}
	if got := exported.Query().Get("ech"); got != ech {
		t.Errorf("exported ech = %q, want %q", got, ech)
	}
}

// Links often carry the base64 list unescaped; a literal "+" is part of it,
// not an encoded space.
func TestVlessECHKeepsUnescapedPlus(t *testing.T) {
	for _, ech := range []string{"AAH+/w==", "AAH%2B%2Fw%3D%3D"} {
		obj, err := ParseVlessURL("vless://b831381d-6324-4d53-ad4f-8cda48b30811@example.com:443?security=tls&sni=example.com&ech=" + ech)
		if err != nil {
			t.Fatal(err)
		}
		if obj.ECHConfigList != "AAH+/w==" {
			t.Errorf("ech=%s parsed as %q, want %q", ech, obj.ECHConfigList, "AAH+/w==")
		}
	}
}

func TestVmessNumericPortAndAid(t *testing.T) {
	payload := base64.StdEncoding.EncodeToString([]byte(`{"add":"1.2.3.4","aid":0,"id":"93637105-bcea-4a68-b089-1bb6091f0b16","net":"tcp","port":27467,"ps":"n","tls":"none","type":"http","v":2}`))
	obj, err := NewFromLink("vmess", "vmess://"+payload)
	if err != nil {
		t.Fatalf("numeric port/aid rejected: %v", err)
	}
	if obj.GetPort() != 27467 {
		t.Fatalf("port = %d", obj.GetPort())
	}
}

func TestSSRejectsCiphersTheCoreRefuses(t *testing.T) {
	for _, m := range []string{"rc4-md5", "aes-128-cfb", "aes-256-cfb", "chacha20-ietf", "none", "plain"} {
		link := "ss://" + base64.RawURLEncoding.EncodeToString([]byte(m+":pw")) + "@1.2.3.4:8388#n"
		if _, err := NewFromLink("ss", link); err == nil || !strings.Contains(err.Error(), "not supported by the core") {
			t.Errorf("%s: err = %v", m, err)
		}
	}
	for _, m := range []string{"aes-128-gcm", "chacha20-ietf-poly1305", "2022-blake3-aes-128-gcm"} {
		link := "ss://" + base64.RawURLEncoding.EncodeToString([]byte(m+":pw")) + "@1.2.3.4:8388#n"
		if _, err := NewFromLink("ss", link); err != nil {
			t.Errorf("%s: %v", m, err)
		}
	}
}

// 3x-ui packs the XHTTP tuning of its vless share links into a top-level
// "mode", a snake_case "x_padding_bytes" and an "extra" JSON blob that
// carries the core's own field names.
func TestVlessXHTTPFrom3xUILink(t *testing.T) {
	extra := `{"mode":"packet-up","scMaxEachPostBytes":"5120","xPaddingBytes":"200-1500","xPaddingHeader":"Referer","xPaddingKey":"x_padding","xPaddingObfsMode":true,"xPaddingPlacement":"cookie","xPaddingMethod":"tokenish","noGRPCHeader":true,"uplinkHTTPMethod":"POST","headers":{"User-Agent":"3x-ui-test"},"xmux":{"cMaxReuseTimes":"64-128","hKeepAlivePeriod":10,"hMaxRequestTimes":"300-600","hMaxReusableSecs":"900-1800","maxConcurrency":"5","maxConnections":0}}`
	link := "vless://b831381d-6324-4d53-ad4f-8cda48b30811@1.2.3.4:443?encryption=none&extra=" +
		url.QueryEscape(extra) +
		"&fp=chrome&host=example.com&mode=packet-up&path=%2Fx&pbk=S0tF&security=reality&sid=abcd&sni=example.com&spx=%2Faa&type=xhttp&x_padding_bytes=200-1500#node"
	obj, err := NewFromLink("vless", link)
	if err != nil {
		t.Fatalf("3x-ui link rejected: %v", err)
	}
	v, ok := obj.(*V2Ray)
	if !ok {
		t.Fatalf("not a *V2Ray: %T", obj)
	}
	if v.XHTTPMode != "packet-up" {
		t.Errorf("XHTTPMode = %q, want packet-up", v.XHTTPMode)
	}
	if v.ScMaxEachPostBytesFrom != 5120 || v.ScMaxEachPostBytesTo != 5120 {
		t.Errorf("ScMaxEachPostBytes = %d-%d, want 5120-5120", v.ScMaxEachPostBytesFrom, v.ScMaxEachPostBytesTo)
	}
	if v.XPaddingBytesFrom != 200 || v.XPaddingBytesTo != 1500 {
		t.Errorf("XPaddingBytes = %d-%d, want 200-1500", v.XPaddingBytesFrom, v.XPaddingBytesTo)
	}
	if !v.XPaddingObfsMode {
		t.Error("XPaddingObfsMode = false, want true")
	}
	if v.XPaddingKey != "x_padding" {
		t.Errorf("XPaddingKey = %q, want x_padding", v.XPaddingKey)
	}
	if v.XPaddingHeader != "Referer" {
		t.Errorf("XPaddingHeader = %q, want Referer", v.XPaddingHeader)
	}
	if v.XPaddingPlacement != "cookie" {
		t.Errorf("XPaddingPlacement = %q, want cookie", v.XPaddingPlacement)
	}
	if v.XPaddingMethod != "tokenish" {
		t.Errorf("XPaddingMethod = %q, want tokenish", v.XPaddingMethod)
	}
	if v.XmuxMaxConcurFrom != 5 || v.XmuxMaxConcurTo != 5 {
		t.Errorf("xmux.maxConcurrency = %d-%d, want 5-5", v.XmuxMaxConcurFrom, v.XmuxMaxConcurTo)
	}
	if v.XmuxMaxConnFrom != 0 || v.XmuxMaxConnTo != 0 {
		t.Errorf("xmux.maxConnections = %d-%d, want unset (0)", v.XmuxMaxConnFrom, v.XmuxMaxConnTo)
	}
	if v.XmuxCMaxReuseFrom != 64 || v.XmuxCMaxReuseTo != 128 {
		t.Errorf("xmux.cMaxReuseTimes = %d-%d, want 64-128", v.XmuxCMaxReuseFrom, v.XmuxCMaxReuseTo)
	}
	if v.XmuxHMaxReqFrom != 300 || v.XmuxHMaxReqTo != 600 {
		t.Errorf("xmux.hMaxRequestTimes = %d-%d, want 300-600", v.XmuxHMaxReqFrom, v.XmuxHMaxReqTo)
	}
	if v.XmuxHMaxReusableFrom != 900 || v.XmuxHMaxReusableTo != 1800 {
		t.Errorf("xmux.hMaxReusableSecs = %d-%d, want 900-1800", v.XmuxHMaxReusableFrom, v.XmuxHMaxReusableTo)
	}
	if v.XmuxHKeepAlive != 10 {
		t.Errorf("xmux.hKeepAlivePeriod = %d, want 10", v.XmuxHKeepAlive)
	}
	if !v.NoGRPCHeader {
		t.Error("noGRPCHeader = false, want true")
	}
	if v.NoSSEHeader {
		t.Error("noSSEHeader = true, want false (absent from the blob)")
	}
	if v.UplinkHTTPMethod != "POST" {
		t.Errorf("uplinkHTTPMethod = %q, want POST", v.UplinkHTTPMethod)
	}
	if v.XHTTPHeaders != `{"User-Agent":"3x-ui-test"}` {
		t.Errorf("XHTTPHeaders = %q, want the blob's headers object", v.XHTTPHeaders)
	}
	if v.Host != "example.com" || v.Path != "/x" || v.SNI != "example.com" || v.PublicKey != "S0tF" {
		t.Errorf("basic fields lost: %+v", v)
	}
	// the parsed values must reach the generated core config in the
	// shorthand the core accepts
	cfg, err := obj.Configuration(PriorInfo{Tag: "t"})
	if err != nil {
		t.Fatalf("Configuration: %v", err)
	}
	b, err := json.Marshal(cfg.CoreOutbound.StreamSettings.XHTTPSettings)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, want := range []string{`"mode":"packet-up"`, `"xPaddingBytes":"200-1500"`, `"xPaddingObfsMode":true`, `"xPaddingKey":"x_padding"`, `"xPaddingHeader":"Referer"`, `"xPaddingPlacement":"cookie"`, `"xPaddingMethod":"tokenish"`, `"scMaxEachPostBytes":5120`, `"maxConcurrency":5`, `"cMaxReuseTimes":"64-128"`, `"hMaxRequestTimes":"300-600"`, `"hMaxReusableSecs":"900-1800"`, `"hKeepAlivePeriod":10`, `"noGRPCHeader":true`, `"uplinkHTTPMethod":"POST"`, `"User-Agent":"3x-ui-test"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("generated config lacks %s: %s", want, b)
		}
	}
	if strings.Contains(string(b), "maxConnections") {
		t.Errorf("a 0 maxConnections must stay unset: %s", b)
	}
}

// a link carrying both styles keeps the v2rayA parameters.
func TestVlessXHTTPPrefersOwnParamsOver3xUI(t *testing.T) {
	extra := `{"mode":"packet-up","xPaddingBytes":"200-1500","xPaddingObfsMode":true,"xPaddingHeader":"Foreign","noGRPCHeader":true,"noSSEHeader":true,"uplinkHTTPMethod":"POST","headers":{"X-Foreign":"2"},"xmux":{"maxConcurrency":"5"}}`
	link := "vless://b831381d-6324-4d53-ad4f-8cda48b30811@1.2.3.4:443?extra=" +
		url.QueryEscape(extra) +
		"&mode=packet-up&type=xhttp&xhttpMode=stream-up&x_padding_bytes=200-1500&xPaddingBytesFrom=7&xPaddingBytesTo=9&xmuxMaxConcurFrom=8&xmuxMaxConcurTo=8" +
		"&noGRPCHeader=false&noSSEHeader=false&xPaddingObfsMode=false&xPaddingHeader=Own&uplinkHTTPMethod=PUT&xhttpHeaders=" + url.QueryEscape(`{"X-Own":"1"}`)
	obj, err := NewFromLink("vless", link)
	if err != nil {
		t.Fatal(err)
	}
	v := obj.(*V2Ray)
	if v.XHTTPMode != "stream-up" {
		t.Errorf("XHTTPMode = %q, want stream-up", v.XHTTPMode)
	}
	if v.XPaddingBytesFrom != 7 || v.XPaddingBytesTo != 9 {
		t.Errorf("XPaddingBytes = %d-%d, want 7-9", v.XPaddingBytesFrom, v.XPaddingBytesTo)
	}
	if v.XmuxMaxConcurFrom != 8 || v.XmuxMaxConcurTo != 8 {
		t.Errorf("xmux.maxConcurrency = %d-%d, want 8-8", v.XmuxMaxConcurFrom, v.XmuxMaxConcurTo)
	}
	if v.NoGRPCHeader {
		t.Error("NoGRPCHeader = true, want false (an explicit own false must win over the blob's true)")
	}
	if v.NoSSEHeader {
		t.Error("NoSSEHeader = true, want false (an explicit own false must win over the blob's true)")
	}
	if v.XPaddingObfsMode {
		t.Error("XPaddingObfsMode = true, want false (an explicit own false must win over the blob's true)")
	}
	if v.XPaddingHeader != "Own" {
		t.Errorf("XPaddingHeader = %q, want Own (own param must win over the blob)", v.XPaddingHeader)
	}
	if v.UplinkHTTPMethod != "PUT" {
		t.Errorf("UplinkHTTPMethod = %q, want PUT", v.UplinkHTTPMethod)
	}
	if v.XHTTPHeaders != `{"X-Own":"1"}` {
		t.Errorf("XHTTPHeaders = %q, want the own parameter's JSON", v.XHTTPHeaders)
	}
}

// the core panics on a scMaxEachPostBytes with a non-positive minimum, a
// negative scMaxBufferedPosts and a negative xPaddingBytes, so such values
// must not reach the generated config; they stay visible in the model.
func TestVlessXHTTPNegativeRangesDoNotReachConfig(t *testing.T) {
	link := "vless://b831381d-6324-4d53-ad4f-8cda48b30811@1.2.3.4:443?encryption=none&type=xhttp&xhttpMode=packet-up" +
		"&xPaddingBytesFrom=-200&xPaddingBytesTo=1500&scMaxEachPostBytesFrom=-5&scMaxEachPostBytesTo=10&scMaxBufferedPosts=-3#node"
	obj, err := NewFromLink("vless", link)
	if err != nil {
		t.Fatal(err)
	}
	v := obj.(*V2Ray)
	if v.XPaddingBytesFrom != -200 || v.XPaddingBytesTo != 1500 {
		t.Errorf("XPaddingBytes = %d-%d, want -200-1500 (the model keeps the value)", v.XPaddingBytesFrom, v.XPaddingBytesTo)
	}
	if v.ScMaxEachPostBytesFrom != -5 || v.ScMaxEachPostBytesTo != 10 {
		t.Errorf("ScMaxEachPostBytes = %d-%d, want -5-10 (the model keeps the value)", v.ScMaxEachPostBytesFrom, v.ScMaxEachPostBytesTo)
	}
	if v.ScMaxBufferedPosts != -3 {
		t.Errorf("ScMaxBufferedPosts = %d, want -3 (the model keeps the value)", v.ScMaxBufferedPosts)
	}
	cfg, err := obj.Configuration(PriorInfo{Tag: "t"})
	if err != nil {
		t.Fatalf("Configuration: %v", err)
	}
	b, err := json.Marshal(cfg.CoreOutbound.StreamSettings.XHTTPSettings)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, absent := range []string{`"xPaddingBytes"`, `"scMaxEachPostBytes"`, `"scMaxBufferedPosts"`} {
		if strings.Contains(string(b), absent) {
			t.Errorf("generated config carries a value the core refuses, %s: %s", absent, b)
		}
	}
}

// a zero minimum is what the core accepts for xPaddingBytes (no padding), so
// it must still reach the config.
func TestVlessXHTTPZeroMinimumPaddingIsEmitted(t *testing.T) {
	link := "vless://b831381d-6324-4d53-ad4f-8cda48b30811@1.2.3.4:443?encryption=none&type=xhttp&xhttpMode=packet-up&xPaddingBytesFrom=0&xPaddingBytesTo=100#node"
	obj, err := NewFromLink("vless", link)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := obj.Configuration(PriorInfo{Tag: "t"})
	if err != nil {
		t.Fatalf("Configuration: %v", err)
	}
	b, err := json.Marshal(cfg.CoreOutbound.StreamSettings.XHTTPSettings)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(b), `"xPaddingBytes":"0-100"`) {
		t.Errorf("generated config lacks the 0-100 padding range: %s", b)
	}
}

// a link value above the int32 max truncates to a negative endpoint when the
// config is built, which the core panics on; the bound must be checked on the
// truncated value, so an out-of-int32 value must not reach the config.
func TestVlessXHTTPInt32OverflowRangesDoNotReachConfig(t *testing.T) {
	link := "vless://b831381d-6324-4d53-ad4f-8cda48b30811@1.2.3.4:443?encryption=none&type=xhttp&xhttpMode=packet-up" +
		"&xPaddingBytesFrom=3000000000&xPaddingBytesTo=1500" +
		"&scMaxEachPostBytesFrom=3000000000&scMaxEachPostBytesTo=10#node"
	obj, err := NewFromLink("vless", link)
	if err != nil {
		t.Fatal(err)
	}
	v := obj.(*V2Ray)
	if v.ScMaxEachPostBytesFrom != 3000000000 || v.XPaddingBytesFrom != 3000000000 {
		t.Errorf("model = %d-%d / %d-%d, want the 64-bit link values kept",
			v.ScMaxEachPostBytesFrom, v.ScMaxEachPostBytesTo, v.XPaddingBytesFrom, v.XPaddingBytesTo)
	}
	cfg, err := obj.Configuration(PriorInfo{Tag: "t"})
	if err != nil {
		t.Fatalf("Configuration: %v", err)
	}
	b, err := json.Marshal(cfg.CoreOutbound.StreamSettings.XHTTPSettings)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, absent := range []string{`"xPaddingBytes"`, `"scMaxEachPostBytes"`} {
		if strings.Contains(string(b), absent) {
			t.Errorf("generated config carries a value the core refuses, %s: %s", absent, b)
		}
	}
}
