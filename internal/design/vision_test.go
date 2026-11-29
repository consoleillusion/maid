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
		"flowchart TB",
		"user([User])",
		`user -- "questions by elicitation and natural language" --> agent`,
		`agent -. "answers in natural language or structured data" .-> user`,
		`user -. "information" .-> design`,
		`agent -- "records answers" --> design`,
		`agent -- "structured calls" --> mcp`,
		`mcp -. "structured response" .-> agent`,
		`agent -- "commit" --> mcp`,
		"design --> roadmap",
		"roadmap --> milestone",
		"milestone --> workitems",
		"workitems --> acceptance",
		"acceptance --> mergequeue",
		`mergequeue -. "accept or reject" .-> mcp`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("design/vision/vision.md does not contain %q", want)
		}
	}
	user := strings.Index(text, "user([User])")
	design := strings.Index(text, "design[(design/)]")
	acceptance := strings.Index(text, "acceptance[(Acceptance tests)]")
	if user < 0 || design < 0 || acceptance < 0 || !(user < design && design < acceptance) {
		t.Errorf("diagram order must be user, design, acceptance; got %d, %d, %d", user, design, acceptance)
	}
}
