package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSutraHistoryDiffCLI(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "sutra-history.exe")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build sutra-history: %v\n%s", err, output)
	}
	fixture := func(name, data string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	first := fixture("first.json", `{"inputs":true,"steps":[{"seq":1,"kind":"activity","name":"example","input":{"count":1}}]}`)
	second := fixture("second.json", `{"inputs":true,"steps":[{"seq":1,"kind":"activity","name":"example","input":{"count":2}}]}`)
	invalid := fixture("invalid.json", `{"steps":[`)
	missing := filepath.Join(dir, "missing.json")

	for _, tc := range []struct {
		name   string
		args   []string
		code   int
		output string
	}{
		{"flag before paths", []string{"-ignore-inputs", first, second}, 0, "same:"},
		{"flag after paths", []string{first, second, "-ignore-inputs"}, 0, "same:"},
		{"different history", []string{first, second}, 1, "1 difference(s)"},
		{"missing file", []string{missing, second}, 2, "missing.json"},
		{"invalid second file", []string{first, invalid}, 2, "invalid.json"},
		{"unknown trailing flag", []string{first, second, "-unknown"}, 2, "flag provided but not defined: -unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			command := exec.Command(binary, append([]string{"-diff"}, tc.args...)...)
			output, err := command.CombinedOutput()
			if err != nil && command.ProcessState == nil {
				t.Fatal(err)
			}
			if code := command.ProcessState.ExitCode(); code != tc.code || !strings.Contains(string(output), tc.output) {
				t.Fatalf("exit = %d, output = %q, want exit %d and %q", code, output, tc.code, tc.output)
			}
		})
	}
}
