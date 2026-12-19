package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestIPInputBoundaries(t *testing.T) {
	for _, tool := range []string{"bash", "jq", "awk"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("requires %s", tool)
		}
	}
	script, err := os.ReadFile("prepare-inputs.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, v4, v6 string
		valid        bool
	}{
		{"missing final newline", "192.0.2.0/24", "2001:db8::/32", true},
		{"CRLF", "192.0.2.0/24\r\n\r\n", "2001:db8::/32\r\n", true},
		{"empty v4", " \n", "2001:db8::/32", false},
		{"empty v6", "192.0.2.0/24", "\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.Mkdir(filepath.Join(root, "scripts"), 0755); err != nil {
				t.Fatal(err)
			}
			for file, contents := range map[string]string{
				"scripts/prepare-inputs.sh": string(script),
				"git": `#!/usr/bin/env bash
set -eu
if [[ "$1" != clone ]]; then echo sample-commit; exit 0; fi
dest="${!#}"
mkdir -p "$dest/data"
touch "$dest/data/example"
printf '%s' "$V4" > "$dest/china.txt"
printf '%s' "$V6" > "$dest/china6.txt"
`,
				"go": `#!/usr/bin/env bash
set -eu
for arg; do
  if [[ "$arg" == --outputdir=* ]]; then echo full:example.org > "${arg#*=}/example.txt"; fi
done
`,
			} {
				if err := os.WriteFile(filepath.Join(root, file), []byte(contents), 0755); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("bash", "scripts/prepare-inputs.sh")
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "PATH="+root+":"+os.Getenv("PATH"), "V4="+tc.v4, "V6="+tc.v6)
			output, err := cmd.CombinedOutput()
			if (err == nil) != tc.valid {
				t.Fatalf("prepare: %v %s", err, output)
			}
			if tc.valid {
				data, err := os.ReadFile(filepath.Join(root, "add", "cn-ip.list"))
				if err != nil || string(data) != "192.0.2.0/24\n2001:db8::/32\n" {
					t.Errorf("cn-ip.list: %q, %v", data, err)
				}
			}
		})
	}
}
