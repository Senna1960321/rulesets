// Verify the six published formats against the decompiled SRS for each
// generated category. A successful config check does not necessarily read
// external providers, and matching counts cannot detect swapped entries.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// sing-box emits a single string for a one-element field.
type values []string

func (v *values) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var one string
		if err := json.Unmarshal(data, &one); err != nil {
			return err
		}
		*v = values{one}
		return nil
	}
	return json.Unmarshal(data, (*[]string)(v))
}

func readJSON(name string, dest any) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

func verify(root, id string) error {
	var srs struct{ Rules []map[string]values }
	if err := readJSON(filepath.Join(root, ".build", "decompiled", id+".json"), &srs); err != nil {
		return err
	}

	var canonical, portable, qx []string
	for _, rule := range srs.Rules {
		for key, items := range rule {
			for _, value := range items {
				var kind, qtype, option string
				switch key {
				case "domain":
					kind, qtype = "DOMAIN", "host"
				case "domain_suffix":
					kind, qtype = "DOMAIN-SUFFIX", "host-suffix"
				case "domain_keyword":
					kind, qtype = "DOMAIN-KEYWORD", "host-keyword"
				case "domain_regex":
					// Regex entries are intentionally omitted by all four list clients.
					canonical = append(canonical, "DOMAIN-REGEX,"+value)
					continue
				case "ip_cidr":
					kind, qtype, option = "IP-CIDR", "ip-cidr", ",no-resolve"
					if strings.Contains(value, ":") {
						kind, qtype = "IP-CIDR6", "ip6-cidr"
					}
				default:
					return fmt.Errorf("unsupported generated SRS field %q", key)
				}
				canonical = append(canonical, kind+","+value)
				portable = append(portable, kind+","+value+option)
				qx = append(qx, qtype+","+value+","+id)
			}
		}
	}
	// Preserve multiplicity but permit different ordering across formats.
	slices.Sort(canonical)
	slices.Sort(portable)
	slices.Sort(qx)

	pub := filepath.Join(root, "publish")
	data, err := os.ReadFile(filepath.Join(pub, "mihomo", id+".yaml"))
	if err != nil {
		return err
	}
	var yamlFile struct {
		Payload []string `yaml:"payload"`
	}
	if err := yaml.Unmarshal(data, &yamlFile); err != nil {
		return fmt.Errorf("mihomo: %w", err)
	}
	slices.Sort(yamlFile.Payload)
	if !slices.Equal(canonical, yamlFile.Payload) {
		return fmt.Errorf("mihomo payload differs from decompiled SRS")
	}

	for _, client := range []string{"surge", "loon", "shadowrocket", "quantumultx"} {
		data, err := os.ReadFile(filepath.Join(pub, client, id+".list"))
		if err != nil {
			return err
		}
		want := portable
		if client == "quantumultx" {
			want = qx
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
		slices.Sort(lines)
		if !slices.Equal(want, lines) {
			return fmt.Errorf("%s entries differ from the expected portable rules", client)
		}
	}
	return nil
}

func run() error {
	var sets []struct{ ID string }
	if err := readJSON(".build/rulesets.json", &sets); err != nil {
		return err
	}
	for _, set := range sets {
		if err := verify(".", set.ID); err != nil {
			return fmt.Errorf("%s: %w", set.ID, err)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
