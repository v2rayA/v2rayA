package service

import (
	"reflect"
	"testing"

	"github.com/v2rayA/v2rayA/kernel/serverObj"
)

func TestProbeClonePreservesOutbound(t *testing.T) {
	const vless = "vless://b831381d-6324-4d53-ad4f-8cda48b30811@example.com:443?"
	const trojan = "trojan://demo@example.com:443?type=ws&path=%2Fx&host=web.example"
	keys := make(map[string]string)
	for _, link := range []string{
		trojan + "&alpn=http%2F1.1",
		trojan + "&alpn=h2%2Chttp%2F1.1",
		"trojan://demo@example.com:443?type=grpc&serviceName=test&alpn=h2",
		vless + "security=tls&type=grpc&host=front.example&serviceName=test",
		vless + "security=none&encryption=mlkem768x25519plus.native.0rtt.AAAA&flow=xtls-rprx-vision",
		vless + "security=REALITY&pbk=key&sid=abcd&spx=%2Ftest&pqv=verify",
		"socks5://demo:@example.com:1080",
		"http-proxy://demo:@example.com:8080",
	} {
		t.Run(link, func(t *testing.T) {
			node, err := ResolveURL(link)
			if err != nil {
				t.Fatal(err)
			}
			key := node.ExportToURL()
			if previous, ok := keys[key]; ok {
				t.Errorf("same subscription deduplication key as %s", previous)
			}
			keys[key] = link
			clone := cloneProbeNodes([]serverObj.ServerObj{node})[0]
			if clone == nil {
				t.Fatal("failed to clone node")
			}
			info := serverObj.PriorInfo{Tag: "proxy"}
			want, err := node.Configuration(info)
			if err != nil {
				t.Fatal(err)
			}
			got, err := clone.Configuration(info)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.CoreOutbound, want.CoreOutbound) {
				t.Errorf("probe outbound changed after export to %s", key)
			}
		})
	}
}
