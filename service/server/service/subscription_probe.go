package service

import (
	"context"
	"fmt"
	"time"

	"github.com/v2rayA/v2rayA/db/configure"
	"github.com/v2rayA/v2rayA/kernel/serverObj"
)

func probeSubscriptionWithContext(ctx context.Context, nodes []serverObj.ServerObj, url string) (bool, error) {
	if err := ValidateNodeProbe("proxy", url); err != nil {
		return false, err
	}
	return anyReachable(ctx, nodes, url, 5*time.Second)
}

func anyReachable(ctx context.Context, nodes []serverObj.ServerObj, url string, timeout time.Duration) (bool, error) {
	which := make([]*configure.Which, len(nodes))
	for i := range which {
		which[i] = new(configure.Which)
	}
	healthy := false
	err := withProbeCore(ctx, nodes, which, func(routes []probeRoute) error {
		// One request at a time leaves no probes running after the first success.
		var localErr error
		for i, route := range routes {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if route.port == "" && route.node == nil {
				return fmt.Errorf("unsupported probe candidate")
			}
			ok, err := httpLatency(ctx, which[i], route, timeout, url)
			if err != nil {
				localErr = err
			} else if ok {
				healthy = true
				return ctx.Err()
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return localErr
	})
	return healthy, err
}

func cloneProbeNodes(servers []serverObj.ServerObj) []serverObj.ServerObj {
	clones := make([]serverObj.ServerObj, len(servers))
	for i, server := range servers {
		if server == nil {
			continue
		}
		if _, plugin := server.(*serverObj.Plugin); plugin {
			continue
		}
		clone, err := ResolveURL(server.ExportToURL())
		if err == nil {
			clones[i] = clone
		}
	}
	return clones
}
