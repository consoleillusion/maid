package design

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// design section: brand#palette
func TestOwnBrandPalette(t *testing.T) {
	// Purpose: check that the branding chapter names the five palette colours.
	b, err := os.ReadFile(filepath.Join("..", "..", Dir, "brand", "visual-identity.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	for _, want := range []string{
		"| Base (page) | `#f7f8f7` | `#1b1c1c` |",
		"| Surface (code fill) | `#ebecea` | `#252626` |",
		"| Accent | `#4a6a5c` | `#8fb4a1` |",
		"| Text | `#1c1d1c` | `#dcdfdf` |",
		"| Muted text | `#5a5b5a` | `#989a9a` |",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("design/brand/visual-identity.md does not contain %q", want)
		}
	}
}

// design section: developer-docs#bundled-fonts
func TestOwnBundledFonts(t *testing.T) {
	// Purpose: every font family the book names is bundled with its licence.
	for _, name := range []string{
		"Inter-Variable.ttf",
		"Inter-Italic-Variable.ttf",
		"SourceSerif4-Variable.ttf",
		"SourceSerif4-Italic-Variable.ttf",
		"JetBrainsMono-Variable.ttf",
		"JetBrainsMono-Italic-Variable.ttf",
		"SchibstedGrotesk-Variable.ttf",
		"OFL-Inter.txt",
		"OFL-SourceSerif4.txt",
		"OFL-JetBrainsMono.txt",
		"OFL-SchibstedGrotesk.txt",
	} {
		if _, err := os.Stat(filepath.Join("..", "..", Dir, "fonts", name)); err != nil {
			t.Errorf("design/fonts/%s is missing", name)
		}
	}
}
