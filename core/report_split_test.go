package core

import (
	"os"
	"strings"
	"testing"
)

func TestReportsLinkSplitIPFiles(t *testing.T) {
	withWorkingDirectory(t, t.TempDir())
	split := AppleOutput{Enable: true}
	cfg := &Config{Global: GlobalConfig{Mihomo: MihomoOutput{Enable: true, YAML: true}, Surge: split, Loon: split, Shadowrocket: split, QuantumultX: split}}
	cat := Category{Name: "sample"}
	res := &ProcessedResult{ExactCounts: map[string]int{}, IPRules: map[string][]string{"IP-CIDR": {"192.0.2.0/24"}}}
	ExportFiles(cat, res, cfg, false)
	if err := os.WriteFile("publish/singbox/sample_ip.srs", []byte("fixture"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg.Global.Singbox = SingboxOutput{Enable: true, SRS: true}
	downloads := func() string { return buildClientDownloads("org/repo", cat.Name, ResolveClients(cfg.Global, cat)) }
	for _, path := range []string{"mihomo/sample_ip.yaml", "singbox/sample_ip.srs", "surge/sample_ip.list", "loon/sample_ip.list", "shadowrocket/sample_ip.list", "quantumultx/sample_ip.list"} {
		if !strings.Contains(downloads(), "/publish/"+path+")") {
			t.Errorf("missing %s in %q", path, downloads())
		}
	}
	if err := os.WriteFile("publish/surge/sample.list", []byte("DOMAIN,example.org"), 0644); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(downloads(), "surge/sample.list") || !strings.Contains(downloads(), "surge/sample_ip.list") {
		t.Errorf("missing mixed files: %s", downloads())
	}
	cfg.Global.Surge.SingleFile = true
	cfg.Global.Singbox.Enable = false
	if strings.Contains(downloads(), "surge/sample_ip.list") || strings.Contains(downloads(), "singbox/") {
		t.Errorf("unexpected links: %s", downloads())
	}
}
