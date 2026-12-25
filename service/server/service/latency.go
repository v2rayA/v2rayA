package service

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/v2rayA/v2rayA/common"
	"github.com/v2rayA/v2rayA/common/httpClient"
	"github.com/v2rayA/v2rayA/common/resolv"
	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/coreObj"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
	"github.com/v2rayA/v2rayA/kernel/v2ray"
	"github.com/v2rayA/v2rayA/pkg/util/log"
)

const HttpTestURL = "https://gstatic.com/generate_204"

type ProbeProgress func(configure.Which)

func (report ProbeProgress) send(w *configure.Which, started bool) {
	if report == nil {
		return
	}
	event := configure.Which{NodeRef: w.NodeRef}
	if !started {
		event.Latency = w.Latency
	}
	report(event)
}

func Ping(which []*configure.Which, timeout time.Duration, report ProbeProgress) (_ []*configure.Which, err error) {
	var whiches = configure.NewWhiches(which)
	// Deduplicate whiches to Ping
	which = whiches.GetNonDuplicated()
	// Do not remove interception for a dashboard probe: unrelated traffic
	// could otherwise escape directly during this window. Only the probe's
	// TCP and DNS sockets bypass interception: marked on Linux, bound to
	// the physical egress interface for macOS and Windows TUN.
	dialer := httpClient.DirectDialer(timeout, v2ray.IsTransparentOn(configure.GetSettingNotNil()))
	// Multi-threaded asynchronous ping
	loc := configure.NewLocator()
	wg := new(sync.WaitGroup)
	for i, v := range which {
		if v.TYPE == configure.SubscriptionType { // subscriptions cannot be pinged
			continue
		}
		wg.Add(1)
		go func(i int) {
			report.send(which[i], true)
			_ = which[i].PingWithDialer(loc, timeout, dialer)
			report.send(which[i], false)
			wg.Done()
		}(i)
	}
	wg.Wait()
	for i := len(which) - 1; i >= 0; i-- {
		if which[i].TYPE == configure.SubscriptionType { // do not return subscriptionType
			which = append(which[:i], which[i+1:]...)
		}
	}
	return which, nil
}

func addHosts(tmpl *v2ray.Template, vms []serverObj.ServerObj) {
	if tmpl.DNS == nil {
		tmpl.DNS = new(coreObj.DNS)
	}
	if tmpl.DNS.Hosts == nil {
		tmpl.DNS.Hosts = make(coreObj.Hosts)
	}
	const concurrency = 5
	var mu sync.Mutex
	var limit = make(chan struct{}, concurrency)
	var wg = sync.WaitGroup{}
	for _, v := range vms {
		if v != nil && net.ParseIP(v.GetHostname()) == nil {
			limit <- struct{}{}
			wg.Add(1)
			go func(addr string) {
				defer func() {
					wg.Done()
					<-limit
				}()
				ips, err := resolv.LookupHost(addr)
				if err != nil {
					return
				}
				if len(ips) > 0 {
					ips = v2ray.FilterIPs(ips)
					if len(ips) == 0 {
						return
					}
					mu.Lock()
					tmpl.DNS.Hosts[addr] = ips
					mu.Unlock()
				}
			}(v.GetHostname())
		}
	}
	wg.Wait()
}

func TestHttpLatency(ctx context.Context, which []*configure.Which, timeout time.Duration, maxParallel int, showLog bool, customTestUrl string, report ProbeProgress) ([]*configure.Which, error) {
	if err := ValidateNodeProbe("proxy", customTestUrl); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var whiches = configure.NewWhiches(which)
	which = whiches.Get()
	for i := len(which) - 1; i >= 0; i-- {
		if which[i].TYPE == configure.SubscriptionType { // remove subscriptionType
			which = append(which[:i], which[i+1:]...)
		}
	}
	if len(which) == 0 {
		return which, nil
	}
	vms := make([]serverObj.ServerObj, len(which))
	//init vmessInfos
	loc := configure.NewLocator()
	for i := range which {
		which[i].Latency = ""
		sr, err := loc.Locate(&which[i].NodeRef)
		if err != nil {
			which[i].Latency = err.Error()
			continue
		}
		vms[i] = sr.ServerObj
	}
	err := withProbeCore(ctx, vms, which, func(routes []probeRoute) error {
		//limit the concurrency
		wg := new(sync.WaitGroup)
		if maxParallel < 1 {
			maxParallel = 1
		}
		cc := make(chan struct{}, maxParallel)
	probes:
		for i := range which {
			if which[i].Latency != "" {
				if showLog {
					log.Warn("Error[%v]%v: %v", i+1, which[i].Latency, which[i].Link)
				}
				continue
			}
			// Bound waiting goroutines as well as requests on large subscriptions.
			select {
			case cc <- struct{}{}:
			case <-ctx.Done():
				break probes
			}
			wg.Add(1)
			go func(i int) {
				defer func() { <-cc; wg.Done() }()
				report.send(which[i], true)
				httpLatency(ctx, which[i], routes[i], timeout, customTestUrl)
				report.send(which[i], false)
				if showLog {
					log.Info("Test done[%v]%v: %v", i+1, which[i].Latency, which[i].Link)
				}
			}(i)
		}
		wg.Wait()
		return nil
	})
	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		completed := make([]*configure.Which, 0, len(which))
		for _, w := range which {
			if w.Latency != "" {
				completed = append(completed, w)
			}
		}
		which = completed
	}
	if err := configure.NewWhiches(which).SaveLatencies(); err != nil {
		return nil, fmt.Errorf("failed to save the latency test result: %v", err)
	}
	return which, ctx.Err()
}

// Manual and scheduled batches share one slot, including during cancellation.
var probeSlot = make(chan struct{}, 1)

type probeRoute struct {
	process *v2ray.Process
	node    serverObj.ServerObj
	port    string
}

func withProbeCore(ctx context.Context, vms []serverObj.ServerObj, which []*configure.Which, run func([]probeRoute) error) error {
	select {
	case probeSlot <- struct{}{}:
		defer func() { <-probeSlot }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if process := v2ray.ProcessManager.Process(); runtime.GOOS == "linux" && process != nil {
		routes := make([]probeRoute, len(vms))
		for i, node := range vms {
			routes[i] = probeRoute{process: process, node: node}
		}
		return run(routes)
	}
	// Reject before building listeners and DNS mappings for the whole batch.
	// startProbeCore rechecks because the batch can consume the remaining headroom.
	if common.IsOpenWrt() {
		if err := checkProbeMemory(); err != nil {
			return err
		}
	}
	routes := make([]probeRoute, len(vms))
	setting := *configure.GetSettingNotNil()
	setting.MuxOn = configure.No
	tmpl := v2ray.NewEmptyTemplate(&setting)
	defer tmpl.Close()
	inboundPortMap := make([]string, len(vms))
	listenAddr := "127.0.0.1"
	var toClose []io.Closer
	defer func() {
		for _, l := range toClose {
			_ = l.Close()
		}
	}()
	for i, v := range vms {
		if v == nil || which[i].Latency != "" {
			continue
		}
		//find a port for the inbound
		t := time.Now()
		var port int
		for {
			l, err := net.Listen("tcp", listenAddr+":0")
			if err == nil {
				port = l.Addr().(*net.TCPAddr).Port
				toClose = append(toClose, l)
				l2, err2 := net.ListenPacket("udp", listenAddr+":"+strconv.Itoa(port))
				if err2 == nil {
					toClose = append(toClose, l2)
					break
				}
			}
			if time.Since(t) > 3*time.Second {
				return fmt.Errorf("could not find a free local port for the latency test within 3 s")
			}
		}
		v2rayInboundPort := strconv.Itoa(port)
		pluginPort := 0
		if v.NeedPluginPort() {
			// find a port for the plugin
			for {
				l, err := net.Listen("tcp", "127.0.0.1:0")
				if err == nil {
					toClose = append(toClose, l)
					port = l.Addr().(*net.TCPAddr).Port
					l2, err2 := net.ListenPacket("udp", "127.0.0.1:"+strconv.Itoa(port))
					if err2 == nil {
						toClose = append(toClose, l2)
						break
					}
				}
				if time.Since(t) > 3*time.Second {
					return fmt.Errorf("could not find a free local port for the latency test within 3 s")
				}
			}
			pluginPort = port
		}
		err := tmpl.InsertMappingOutbound(v, v2rayInboundPort, false, pluginPort, "socks")
		if err != nil {
			if strings.Contains(err.Error(), "unsupported") {
				which[i].Latency = "UNSUPPORTED PROTOCOL"
				continue
			}
			return err
		}
		tmpl.Inbounds[len(tmpl.Inbounds)-1].Listen = listenAddr
		inboundPortMap[i] = v2rayInboundPort
		routes[i].port = v2rayInboundPort
	}
	for _, l := range toClose {
		_ = l.Close()
	}
	toClose = nil
	time.Sleep(30 * time.Millisecond)
	tmpl.Routing.DomainStrategy = "AsIs"
	addHosts(tmpl, vms)
	tmpl.SetOutboundSockopt()
	if len(tmpl.Inbounds) == 0 {
		return run(routes)
	}
	stop, err := startProbeCore(ctx, tmpl, inboundPortMap)
	if err != nil {
		return err
	}
	defer stop()

	return run(routes)
}

var errProbeSetup = errors.New("running core could not prepare node probe")

func httpLatency(ctx context.Context, which *configure.Which, route probeRoute, timeout time.Duration, customTestUrl string) (bool, error) {
	if (route.process != nil && route.node == nil) || (route.process == nil && route.port == "") {
		which.Latency = "SYSTEM ERROR"
		return false, errProbeSetup
	}
	var c *http.Client
	if route.process != nil {
		// net/http detaches pending dials from the request context. Bound the
		// socket handshake too, so canceled checks cannot start a late probe.
		dialCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		c = &http.Client{Transport: &http.Transport{DialContext: func(_ context.Context, _, addr string) (net.Conn, error) {
			conn, err := route.process.DialProbe(dialCtx, route.node, addr)
			if err != nil {
				return nil, errProbeSetup
			}
			return conn, nil
		}}}
	} else {
		var err error
		c, err = httpClient.GetHttpClientWithProxy("socks5://127.0.0.1:" + route.port)
		if err != nil {
			which.Latency = "SYSTEM ERROR"
			return false, err
		}
	}
	defer c.CloseIdleConnections()
	c.Timeout = timeout
	t := time.Now()
	// NOT follow redirects
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	testUrl := HttpTestURL
	if len(customTestUrl) != 0 {
		testUrl = customTestUrl
	}
	req, err := http.NewRequestWithContext(ctx, "GET", testUrl, nil)
	if err != nil {
		which.Latency = "SYSTEM ERROR"
		return false, err
	}
	//req, _ := http.NewRequest("GET", "http://www.gstatic.com/generate_204", nil)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Connection", "close")
	req.Header.Set("User-Agent", "curl/7.70.0")
	resp, err := c.Do(req)
	if err != nil && ctx.Err() != nil {
		return false, ctx.Err()
	}
	if errors.Is(err, errProbeSetup) {
		which.Latency = "SYSTEM ERROR"
		return false, errProbeSetup
	}
	setHTTPLatencyResult(which, resp, err, t)
	return err == nil && resp != nil && resp.StatusCode >= 200 && resp.StatusCode < 300, nil
}

func setHTTPLatencyResult(which *configure.Which, resp *http.Response, err error, started time.Time) {
	if resp != nil {
		defer resp.Body.Close()
	}
	if resp == nil && err == nil {
		which.Latency = "SYSTEM ERROR"
		return
	}
	if err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if err != nil {
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				which.Latency = "TIMEOUT"
				return
			}
			var recErr tls.RecordHeaderError
			if errors.As(err, &recErr) {
				which.Latency = "INVALID"
				return
			}
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				which.Latency = "NOT STABLE"
				return
			}
			log.Debug("HTTP latency proxy request failed: %T", err)
			which.Latency = "PROXY ERROR"
		} else {
			which.Latency = "BAD RESPONSE"
		}
		return
	}
	which.Latency = fmt.Sprintf("%dms", max(1, time.Since(started).Round(time.Millisecond).Milliseconds()))
}

func isSupportedObj(obj serverObj.ServerObj) (bool, error) {
	tmpl := v2ray.NewEmptyTemplate(&configure.Setting{
		RulePortMode: configure.WhitelistMode,
		TcpFastOpen:  configure.Default,
		MuxOn:        configure.No,
		Transparent:  configure.TransparentClose,
	})
	// The template is thrown away: SetAPI would start a traffic producer
	// that nothing closes.
	err := tmpl.InsertMappingOutbound(obj, "0", false, 0, "socks")
	if err != nil {
		if strings.Contains(err.Error(), "unsupported") {
			return false, err
		}
	}
	return true, nil
}
