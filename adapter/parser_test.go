package adapter

import "testing"

func TestParseProxyNormalizesLegacyWebsocketOptions(t *testing.T) {
	mapping := map[string]any{
		"name":       "legacy-vmess-ws",
		"type":       "vmess",
		"server":     "example.com",
		"port":       443,
		"uuid":       "00000000-0000-0000-0000-000000000000",
		"alterId":    0,
		"cipher":     "auto",
		"network":    "ws",
		"ws-path":    "/XLycVF3d/",
		"ws-headers": map[string]any{"Host": "baidu.com"},
	}

	if _, err := ParseProxy(mapping); err != nil {
		t.Fatalf("ParseProxy() error = %v", err)
	}

	wsOpts, ok := mapping["ws-opts"].(map[string]any)
	if !ok {
		t.Fatalf("expected ws-opts to be normalized, got %#v", mapping["ws-opts"])
	}
	if got := wsOpts["path"]; got != "/XLycVF3d/" {
		t.Fatalf("expected ws-opts.path to be normalized, got %#v", got)
	}
	headers, ok := wsOpts["headers"].(map[string]any)
	if !ok {
		t.Fatalf("expected ws-opts.headers to be normalized, got %#v", wsOpts["headers"])
	}
	if got := headers["Host"]; got != "baidu.com" {
		t.Fatalf("expected Host header to be normalized, got %#v", got)
	}
}
