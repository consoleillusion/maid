package design

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteSectionVersionCheck(t *testing.T) {
	// Purpose: a write with the read version succeeds; a stale version fails.
	root := writeDesign(t, map[string]string{"01-a/alpha.md": goodChapter, "01-a/beta.md": betaChapter})
	s, _ := Load(root)
	ex, _ := s.Read([]string{"alpha#one"}, false)
	res, err := s.WriteSection("alpha#one", "### One\nThe design store shall load every chapter.", ex[0].Version)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Fatalf("findings: %+v", res.Findings)
	}
	b, _ := os.ReadFile(filepath.Join(root, "design/01-a/alpha.md"))
	if !strings.Contains(string(b), "load every chapter") || !strings.HasPrefix(string(b), "---\nstyle: ears\n") {
		t.Fatalf("file = %s", b)
	}
	if _, err := s.WriteSection("alpha#one", "### One\nThe design store shall x.", ex[0].Version); !errors.Is(err, ErrStale) {
		t.Fatalf("stale write: err = %v", err)
	}
}

func TestDirectWrites(t *testing.T) {
	// Purpose: any chapter can be changed with a direct write or append.
	root := writeDesign(t, map[string]string{"01-a/alpha.md": goodChapter, "01-a/beta.md": betaChapter})
	s, _ := Load(root)
	if _, err := s.AppendSection("beta", "## New\nText."); err != nil {
		t.Fatalf("append: %v", err)
	}
	if s.Chapter("beta").Section("new") == nil {
		t.Fatal("section missing")
	}
}

func TestCreateChapter(t *testing.T) {
	// Purpose: a new chapter passes the checks and invalid paths are refused.
	root := writeDesign(t, map[string]string{"01-a/alpha.md": goodChapter, "01-a/beta.md": betaChapter})
	s, _ := Load(root)
	res, err := s.CreateChapter(ChapterSpec{Path: "foundation/vision.md", Style: "ste",
		Summary: "Why the project exists.", Body: "# Vision\n\n### Goal\nThe tool is useful.\n"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Fatalf("findings: %+v", res.Findings)
	}
	if _, err := s.CreateChapter(ChapterSpec{Path: "../x.md", Style: "ste", Summary: "x"}); err == nil {
		t.Fatal("path outside design accepted")
	}
}
