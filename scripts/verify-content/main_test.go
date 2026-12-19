package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContentMatchesAcrossFormats(t *testing.T) {
	const portable = "DOMAIN,www.example.org\nDOMAIN-SUFFIX,example.net\nIP-CIDR,192.0.2.0/24,no-resolve\nIP-CIDR6,2001:db8::/32,no-resolve"
	const qx = "host,www.example.org,demo\nhost-suffix,example.net,demo\nip-cidr,192.0.2.0/24,demo\nip6-cidr,2001:db8::/32,demo"
	const yaml = `payload:
  - 'DOMAIN-SUFFIX,example.net'
  - 'DOMAIN-REGEX,^item[0-9]{1,3}\.example$'
  - 'DOMAIN,www.example.org'
  - 'IP-CIDR,192.0.2.0/24'
  - 'IP-CIDR6,2001:db8::/32'
`
	const decoded = `{"rules":[
  {"domain":"www.example.org"},{"domain_suffix":["example.net"]},
  {"domain_regex":"^item[0-9]{1,3}\\.example$"},
  {"ip_cidr":["192.0.2.0/24","2001:db8::/32"]}]}`
	for _, tc := range []struct{ name, path, body string }{
		{"reordered rules and omitted regex", "", ""},
		{"invalid YAML", "publish/mihomo/demo.yaml", strings.Replace(yaml, "www", "w'ww", 1)},
		{"wrong type", "publish/mihomo/demo.yaml", strings.Replace(yaml, "DOMAIN,", "OTHER,", 1)},
		{"wrong policy", "publish/quantumultx/demo.list", strings.Replace(qx, ",demo", ",other", 1)},
		{"same row count", "publish/surge/demo.list", strings.Replace(portable, "www.", "m.", 1)},
		{"duplicate replaces row", "publish/loon/demo.list", strings.Replace(portable, "DOMAIN,www.example.org", "DOMAIN-SUFFIX,example.net", 1)},
		{"missing modifier", "publish/shadowrocket/demo.list", strings.Replace(portable, ",no-resolve", "", 1)},
		{"swapped SRS", ".build/decompiled/demo.json", strings.Replace(decoded, "www.", "shop.", 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			files := map[string]string{
				".build/decompiled/demo.json":    decoded,
				"publish/mihomo/demo.yaml":       yaml,
				"publish/surge/demo.list":        portable,
				"publish/loon/demo.list":         portable + "\n",
				"publish/shadowrocket/demo.list": strings.ReplaceAll(portable, "\n", "\r\n"),
				"publish/quantumultx/demo.list":  qx,
			}
			if tc.path != "" {
				files[tc.path] = tc.body
			}
			for name, body := range files {
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if err := verify(root, "demo"); (err == nil) != (tc.path == "") {
				t.Fatalf("verify = %v", err)
			}
		})
	}
}
