package scripts

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestManifestRequiresCompleteMetadata(t *testing.T) {
	for _, tool := range []string{"bash", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("requires %s", tool)
		}
	}
	script, err := os.ReadFile("generate-manifest.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, tool, script string }{
		{"valid", "", ""},
		{"blank verification", ".build/verification.json", "  "},
		{"missing verification", ".build/verification.json", "{}"},
		{"unsuccessful verification", ".build/verification.json", `{"status":"failed","ruleset_count":1,"rulesets":{"a":{}}}`},
		{"different input count", ".build/sources.json", `{"ruleset_count":2}`},
		{"empty sources", ".build/sources.json", " "},
		{"duplicate sources", ".build/sources.json", `{"ruleset_count":1} {"ruleset_count":1}`},
		{"truncated verification", ".build/verification.json", `{"status":"passed","ruleset_count":1,"rulesets":{}}`},
		{"interrupted manifest", "publish/.manifest.Abcd12", "partial"},
		{"checksum failure", "sha256sum", "exit 7"},
		{"checksum failure after output", "sha256sum", "printf '%064d\\n' 0; exit 7"},
		{"bad checksum", "sha256sum", "echo broken"},
		{"revision failure", "git", "exit 9"},
		{"version failure after output", "sing-box", "echo 'sing-box version 1.14.1'; exit 2"},
		{"unexpected version", "mihomo", "echo unexpected"},
		{"unreadable size", "wc", "echo 3; exit 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for _, dir := range []string{"scripts", "publish", ".build", "tools"} {
				if err := os.Mkdir(filepath.Join(root, dir), 0755); err != nil {
					t.Fatal(err)
				}
			}
			put := func(path, contents string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(root, path), []byte(contents), 0755); err != nil {
					t.Fatal(err)
				}
			}
			put("scripts/generate-manifest.sh", string(script))
			put("publish/manifest.json", "previous")
			put("publish/a file.txt", "abc")
			put(".build/verification.json", `{"status":"passed","ruleset_count":1,"rulesets":{"a":{}}}`)
			put(".build/sources.json", `{"ruleset_count":1}`)
			tools := map[string]string{
				"git":       "printf '%040d\\n' 1",
				"sing-box":  "echo 'sing-box version 1.14.1'",
				"mihomo":    "echo 'Mihomo Meta v1.19.31 darwin arm64'",
				"sha256sum": "printf '%064d\\n' 0",
			}
			if strings.Contains(tc.tool, "/") {
				put(tc.tool, tc.script)
			} else if tc.tool != "" {
				tools[tc.tool] = tc.script
			}
			for name, body := range tools {
				put(filepath.Join("tools", name), "#!/bin/sh\n"+body+"\n")
			}
			cmd := exec.Command("bash", "scripts/generate-manifest.sh")
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "PATH="+filepath.Join(root, "tools")+":"+os.Getenv("PATH"))
			message, runErr := cmd.CombinedOutput()
			data, err := os.ReadFile(filepath.Join(root, "publish", "manifest.json"))
			if err != nil {
				t.Fatal(err)
			}
			if tc.tool != "" {
				if runErr == nil || string(data) != "previous" {
					t.Fatalf("failed command must not replace the manifest: %v %s", runErr, message)
				}
				return
			}
			if runErr != nil {
				t.Fatalf("generate: %v %s", runErr, message)
			}
			var got struct {
				Tools map[string]string
				Files []struct {
					Path, SHA256 string
					Size         int
				}
			}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got.Tools["sing_box"] != "1.14.1" || got.Tools["mihomo"] != "1.19.31" || len(got.Files) != 1 || got.Files[0].Path != "a file.txt" || got.Files[0].Size != 3 || got.Files[0].SHA256 != strings.Repeat("0", 64) {
				t.Fatalf("incomplete manifest: %s", data)
			}
		})
	}
}
