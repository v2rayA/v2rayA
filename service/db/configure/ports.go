package configure

type Ports struct {
	Socks5        int      `json:"socks5"`
	Http          int      `json:"http"`
	Socks5WithPac int      `json:"socks5WithPac"`
	HttpWithPac   int      `json:"httpWithPac"`
	Vmess         int      `json:"vmess"`
	Api           ApiPort  `json:"api"`
	HttpAuth      HttpAuth `json:"httpAuth"`
}

type ApiPort struct {
	Port     int      `json:"port"`
	Services []string `json:"services"`
}

// HttpAuth is the username and password list the built-in HTTP inbounds
// (the http and rule-http ports) require while Enabled.
type HttpAuth struct {
	Enabled  bool          `json:"enabled"`
	Accounts []HttpAccount `json:"accounts"`
}

type HttpAccount struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
