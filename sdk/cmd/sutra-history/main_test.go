package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/debrajrout/sutra/sdk/api"
)

func writeHistory(t *testing.T, name, activity, input string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	doc := &api.HistoryDocument{
		Format:  api.HistoryFormat,
		Version: api.HistoryFormatVersion,
		Inputs:  true,
		Run: api.Run{WorkflowID: "workflow-1", WorkflowType: "Example"},
		Steps: []api.Step{{Seq: 1, Kind: "activity", Name: activity, Input: json.RawMessage(input)}},
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDiffFilesExitCodes(t *testing.T) {
	sameA := writeHistory(t, "same-a.json", "Charge", `{"amount":1}`)
	sameB := writeHistory(t, "same-b.json", "Charge", `{"amount":1}`)
	if got := diffFiles([]string{sameA, sameB}, false); got != 0 {
		t.Fatalf("same histories: got exit code %d, want 0", got)
	}

	different := writeHistory(t, "different.json", "Refund", `{"amount":1}`)
	if got := diffFiles([]string{sameA, different}, false); got != 1 {
		t.Fatalf("different histories: got exit code %d, want 1", got)
	}

	if got := diffFiles([]string{sameA}, false); got != 2 {
		t.Fatalf("wrong argument count: got exit code %d, want 2", got)
	}
}

func TestDiffFilesIgnoreInputs(t *testing.T) {
	first := writeHistory(t, "first.json", "Charge", `{"amount":1}`)
	second := writeHistory(t, "second.json", "Charge", `{"amount":2}`)
	if got := diffFiles([]string{first, second}, false); got != 1 {
		t.Fatalf("input difference without ignore: got exit code %d, want 1", got)
	}
	if got := diffFiles([]string{first, second}, true); got != 0 {
		t.Fatalf("input difference with ignore: got exit code %d, want 0", got)
	}
}