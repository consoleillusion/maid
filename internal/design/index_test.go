package design

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// scenario: bulleted index on create
func TestIndexBullets(t *testing.T) {
	// Purpose: index.md holds the title and bulleted paths, grouped by part folder.
	root := t.TempDir()
	for _, c := range [][3]string{{"foundation/vision.md", "vision", "Vision"}, {"method/phases.md", "phases", "Phases"}, {"foundation/glossary.md", "glossary", "Glossary"}} {
		if err := createChapter(t, root, c[0], c[1], c[2]); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(filepath.Join(root, "design/index.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := "# Design\n\n- foundation/vision.md\n- foundation/glossary.md\n- method/phases.md\n"
	if string(b) != want {
		t.Fatalf("index.md = %q, want %q", b, want)
	}
}

// scenario: index is not a chapter
func TestIndexNotLoaded(t *testing.T) {
	// Purpose: index.md has no frontmatter and is not checked as a chapter.
	root := writeDesign(t, map[string]string{
		"index.md":             "# D\n\n- foundation/vision.md\n",
		"foundation/vision.md": chapterText("vision", "foundation"),
	})
	s, _ := Load(root)
	for _, c := range s.Chapters {
		if c.Path == "design/index.md" {
			t.Error("index.md is loaded as a chapter")
		}
	}
	for _, f := range s.Check() {
		if f.Path == "design/index.md" {
			t.Errorf("finding for index.md: %+v", f)
		}
	}
}

// scenario: bulleted paths give the order
func TestOrderBullets(t *testing.T) {
	// Purpose: parts come from folders and titles from the chapters.
	root := writeDesign(t, map[string]string{
		"index.md":             "# D\n\n- method/phases.md\n- foundation/vision.md\n",
		"method/phases.md":     chapterText("phases", "method"),
		"foundation/vision.md": chapterText("vision", "foundation"),
	})
	s, _ := Load(root)
	want := []IndexEntry{{Part: "Method", Title: "T", Path: "design/method/phases.md"}, {Part: "Foundation", Title: "T", Path: "design/foundation/vision.md"}}
	if got := s.Order(); !reflect.DeepEqual(got, want) {
		t.Errorf("Order() = %+v, want %+v", got, want)
	}
}

// heading-numbered scenario: numbered heading
func TestCheckNumberedHeading(t *testing.T) {
	// Purpose: a heading that starts with a position number is an error.
	ch := strings.Replace(chapterText("vision", "foundation"), "# T\n", "# T\n\n## 1. Scope\n\nText.\n", 1)
	root := writeDesign(t, map[string]string{"index.md": "# D\n\n- foundation/vision.md\n", "foundation/vision.md": ch})
	s, _ := Load(root)
	if n := countFindings(s.Check(), "heading-numbered"); n != 1 {
		t.Errorf("%d heading-numbered errors, want 1", n)
	}
}

// scenario: only parts are numbered, in roman numerals
func TestIndexTypRomanParts(t *testing.T) {
	// Purpose: the PDF numbers parts with roman numerals and nothing else.
	root := t.TempDir()
	if err := createChapter(t, root, "foundation/vision.md", "vision", "Vision"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(root, "design/index.typ"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"#set heading(numbering: none)", `numbering("I", part-index + 1)`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("index.typ does not contain %q", want)
		}
	}
}

// scenario: the PDF template supports both modes, a cover image and a lowercase footer
func TestIndexTypModes(t *testing.T) {
	// Purpose: the installed template builds a light and a dark book.
	root := t.TempDir()
	written, err := EnsureIndexFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"design/index.md", "design/index.typ"}
	if !reflect.DeepEqual(written, want) {
		t.Fatalf("EnsureIndexFiles() wrote %v, want %v", written, want)
	}
	b, err := os.ReadFile(filepath.Join(root, "design/index.typ"))
	if err != nil {
		t.Fatal(err)
	}
	typ := string(b)
	for _, want := range []string{
		`sys.inputs.at("mode"`,
		`#let title-case(s)`,
		`#let base = if dark { rgb("#1b1c1c") } else { rgb("#f7f8f7") }`,
		`#let surface = if dark { rgb("#252626") } else { rgb("#ebecea") }`,
		`#let accent = if dark { rgb("#8fb4a1") } else { rgb("#4a6a5c") }`,
		`#let ink = if dark { rgb("#dcdfdf") } else { rgb("#1c1d1c") }`,
		`#let muted = if dark { rgb("#989a9a") } else { rgb("#5a5b5a") }`,
		`faint = color.mix((ink, 45%), (base, 55%), space: oklab)`,
		`rule-colour = color.mix((accent, 22%), (base, 78%), space: oklab)`,
		`cover_image.png`,
		`sys.inputs.at("part-image"`,
		`part_image.png`,
		`transparentize(part-fade)`,
		`if dark { 5% } else { 10% }`,
		`#box(width: 100%, height: 100%)`,
		`place(top + left)`,
		"bottom + left",
		`width: 100%, height: 100%, fit: "cover"`,
		`dx: 2.3cm`,
		`dy: -2.5cm`,
		`title-case(it.body)`,
		`#let breadcrumb(part, chapter)`,
		`if part != ""`,
		`Contents`,
		`set page(footer: breadcrumb(`,
		`chapter-title(path)`,
		`text(font: font, size: 6.8pt, weight: 500, tracking: 0.14em`,
		`#show heading: set text(font: grotesk, weight: 400)`,
		`small-label(font: grotesk)`,
		`text(23pt, font: grotesk, fill: ink)[Contents]`,
		`weight: 700`,
		`Part #numbering("I", part-index + 1) · #part.name`,
		`columns: (auto, 1fr, auto)`,
		`column-gutter: 0.35em`,
		`repeat(text(fill: ink)[.])`,
		`size: 9.6pt`,
		`#let toc-gap = 2mm`,
		`stack(spacing: toc-gap`,
		`part.chapters.slice(1)`,
		`inset: (left: 12mm)`,
		`align(center)[#text(font: grotesk, size: 26pt, fill: ink)[#lower(part.name)]]`,
		`part-title-ink`,
		`ink.transparentize(25%)`,
		`text(36pt, fill: part-title-ink`,
		`text(23pt`,
		`text(14.5pt`,
		`text(11.5pt`,
		`text(10pt`,
		`state("chapter-style", "")`,
		`chapter-style.update(if "style" in meta { str(meta.style) } else { "" })`,
		`small-label(fill: muted)[(#style)]`,
		`pagebreak()`,
		`leading: 0.78em`,
		`spacing: 1.05em`,
		`hyphenate: false`,
		`spacing: 0.78em`,
		`#let book-link(dest, body)`,
		`underline(stroke: link-colour.transparentize(55%)`,
		`size: 0.86em`,
		`size: 7.7pt`,
		`inset: (x: 11pt, y: 10pt)`,
		`radius: 3pt`,
		`size: 8.2pt`,
		`size: 6.6pt`,
		`0.8pt + ink`,
		`0.5pt + rule-colour`,
		`text(fill: faint)[•]`,
		`text(fill: muted, it)`,
		`#let toc-link(name, body, fill: ink)`,
		`link((page: pos.page, x: pos.x, y: pos.y), body)`,
		`numbering("I", part-index + 1)`,
		`breakable: false`,
		`sticky: true`,
		`raw-typst: true`,
		`prefix-label-uses: false`,
		`heading-labels: none`,
		`#metadata(path)#label("toc-chapter-" + path)`,
		`Part #numbering("I", part-index + 1)`,
		`font: grotesk`,
		`#set raw(theme: code-theme)`,
		`constant.numeric`,
	} {
		if !strings.Contains(typ, want) {
			t.Errorf("index.typ does not contain %q", want)
		}
	}
	if again, err := EnsureIndexFiles(root); err != nil || len(again) != 0 {
		t.Fatalf("second EnsureIndexFiles() = %v, %v; want no writes", again, err)
	}
	if strings.Contains(typ, "#let toc-chapter-entry(path) = block(\n  breakable: false,\n  sticky: true") ||
		strings.Contains(typ, "#let toc-part-entry(part-index, part) = block(\n  breakable: false,\n  sticky: true") {
		t.Error("contents entries must not be sticky, so the title shares its page with the first entry")
	}
	if strings.Contains(typ, "Inside cover") || strings.Contains(typ, "vision-summary") {
		t.Error("the book must not render an inside cover")
	}
	for _, bad := range []string{"columns: (18mm, 1fr)", "accent.transparentize(60%)", "run.join([ · ])", "size: 7.6pt", `text(font: grotesk, size: 9pt, fill: muted)[Part`, `[ #lower(part.name)]`, "above: if part-index", "below: 0.8mm", "below: toc-gap", "book-meta", "cover-mark", "upper(title.first())", `sys.inputs.at("version"`, `line(length: 100%, stroke: 0.5pt + ink)`, `line(length: 100%, stroke: 0.5pt + rule-colour)`} {
		if strings.Contains(typ, bad) {
			t.Errorf("the contents still contains %q", bad)
		}
	}
}

// heading-numbered scenario: maid's own design has no position numbers
func TestOwnIndexAndHeadings(t *testing.T) {
	// Purpose: maid's index.md is bulleted paths, and no heading in its design is numbered.
	root := filepath.Join("..", "..", Dir)
	b, err := os.ReadFile(filepath.Join(root, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	idx := string(b)
	if strings.HasPrefix(idx, "---") || !strings.Contains(idx, "\n- vision/vision.md\n") || regexp.MustCompile(`(?m)^\d+\.`).MatchString(idx) {
		t.Errorf("design/index.md is not a title and bulleted paths:\n%s", idx)
	}
	numbered := regexp.MustCompile(`^#{1,6}\s+\d`)
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		c, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		fence := false
		for i, l := range strings.Split(string(c), "\n") {
			if strings.HasPrefix(l, "```") {
				fence = !fence
			}
			if !fence && numbered.MatchString(l) {
				t.Errorf("%s:%d numbered heading: %s", p, i+1, l)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
