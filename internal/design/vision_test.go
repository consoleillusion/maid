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
		"### Participants",
		"### Pipeline",
		"### From commit to acceptance",
		"```mermaid",
		"flowchart LR",
		"user([User])",
		"agent([Agent])",
		`user -->|"answers: natural language or structured"| agent`,
		`agent -->|"questions: natural language or elicitation"| user`,
		`agent -->|"structured calls and commits"| maid`,
		`maid -->|"structured response: next step"| agent`,
		`a["Design spec"] --> b["Roadmap"] --> c["Milestones"] --> d["Areas"]`,
		`e --> f["Failing tests"]`,
		`g --> h(["Accepted by the merge queue"])`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("design/vision/vision.md does not contain %q", want)
		}
	}
	user := strings.Index(text, "user([User])")
	design := strings.Index(text, `a["Design spec"]`)
	acceptance := strings.Index(text, `h(["Accepted by the merge queue"])`)
	if user < 0 || design < 0 || acceptance < 0 || !(user < design && design < acceptance) {
		t.Errorf("diagram order must be user, design, acceptance; got %d, %d, %d", user, design, acceptance)
	}
	if got := strings.Count(text, "## How maid works"); got != 1 {
		t.Errorf("design/vision/vision.md has %d How maid works sections, want 1", got)
	}
	if strings.Contains(text, "vision:how-maid-works-2") {
		t.Error("design/vision/vision.md still has the duplicate How maid works label")
	}
}
