package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCatalogRequiresCorrectClientAndCategory(t *testing.T) {
	for _, tool := range []string{"jq", "bash"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("requires %s", tool)
		}
	}
	root := t.TempDir()
	for _, folder := range []string{"scripts", ".build"} {
		if err := os.Mkdir(filepath.Join(root, folder), 0755); err != nil {
			t.Fatal(err)
		}
	}
	prepared := filepath.Join(root, ".build", "rulesets.json")
	sources := filepath.Join(root, ".build", "sources.json")
	generator, err := os.ReadFile("generate-catalog.sh")
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "scripts", "generate-catalog.sh")
	for path, data := range map[string]string{
		script: string(generator),
		prepared: `[{"id":"one","upstream_key":"one","behavior":"domain","group":"service"},
             {"id":"two","upstream_key":"two","behavior":"ipcidr","group":"ip"}]`,
		sources: `{"ruleset_count":2}`,
	} {
		if err := os.WriteFile(path, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if output, err := exec.Command("bash", script).CombinedOutput(); err != nil {
		t.Fatalf("generate: %v %s", err, output)
	}
	for _, tc := range []struct {
		name, edit string
		valid      bool
	}{
		{"unchanged", ".", true},
		{"reordered", ".rulesets |= reverse", true},
		{"wrong group", `.rulesets[0].group="ip"`, false},
		{"wrong identity", `.rulesets[0].upstream_key="two"`, false},
		{"wrong source", ".sources.ruleset_count=1", false},
		{"wrong category", `.rulesets[0].clients.clash.path="mihomo/two.yaml"`, false},
		{"wrong client", `.rulesets[0].clients.loon.path="surge/one.list"`, false},
		{"wrong format", `.rulesets[0].clients.singbox.format="text"`, false},
		{"missing policy", "del(.rulesets[0].clients.quantumultx.requires_force_policy)", false},
		{"missing category", "del(.rulesets[1])", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := exec.Command("jq", tc.edit, filepath.Join(root, "publish", "catalog.json")).Output()
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "candidate.json")
			if err := os.WriteFile(path, data, 0644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("jq", "-e", "--slurpfile", "prepared", prepared, "--slurpfile", "sources", sources, "-f", "verify-catalog.jq", path)
			if output, err := cmd.CombinedOutput(); (err == nil) != tc.valid {
				t.Fatalf("valid = %t, want %t: %v %s", err == nil, tc.valid, err, output)
			}
		})
	}
}
