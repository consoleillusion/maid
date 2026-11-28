package design

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// design section: vision#how-maid-works
func TestOwnVisionDescribesFlow(t *testing.T) {
	// Purpose: check that the vision describes the two loops and the chain.
	b, err := os.ReadFile(filepath.Join("..", "..", Dir, "vision", "vision.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for _, want := range []string{
		"## How maid works",
		"### Agent and user",
		"### Agent and maid",
		"### Design to acceptance",
		"```mermaid",
		`agent -- "elicitation and natural language" --> user`,
		`user -- "structured response and natural language" --> agent`,
		`agent -- "structured calls" --> mcp`,
		`mcp -- "structured response" --> agent`,
		`agent -- "commit" --> mcp`,
		"design --> roadmap",
		"roadmap --> milestone",
		"milestone --> workitems",
		"workitems --> acceptance",
		"acceptance --> mergequeue",
		`mergequeue -- "accept or reject" --> mcp`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("design/vision/vision.md does not contain %q", want)
		}
	}
}
