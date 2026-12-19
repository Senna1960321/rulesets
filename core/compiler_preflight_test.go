package core

import (
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMissingMRSInputsDoNotStartSRSWorkers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell fixture")
	}
	dir := t.TempDir()
	withWorkingDirectory(t, dir)
	t.Setenv("PATH", dir)
	if err := os.Mkdir("process", 0755); err != nil {
		t.Fatal(err)
	}
	for path, data := range map[string]string{
		"sing-box":                "#!/bin/sh\n: > started\n",
		"mihomo":                  "#!/bin/sh\n: > started\n",
		"process/srs_sample.json": `{"version":5,"rules":[]}`,
	} {
		if err := os.WriteFile(path, []byte(data), 0755); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &Config{Global: GlobalConfig{Singbox: SingboxOutput{Enable: true, SRS: true}, Mihomo: MihomoOutput{Enable: true, MRS: true}}, Categories: []Category{{Name: "sample"}}}
	if err := CompileAll(cfg); err == nil || !strings.Contains(err.Error(), "没有生成 MRS 输入") {
		t.Fatalf("missing MRS error: %v", err)
	}
	// Allow a mistakenly queued command to run before leaving the fixture directory.
	for deadline := time.Now().Add(time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat("started"); !os.IsNotExist(err) {
			t.Fatal("a compiler ran despite missing MRS inputs")
		}
	}
}
