package design

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// design section: brand#palette
func TestOwnBrandPalette(t *testing.T) {
	// Purpose: check that the branding chapter names the dark text colour.
	b, err := os.ReadFile(filepath.Join("..", "..", Dir, "brand", "visual-identity.md"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "| Text | `#000000` | `#fafafa` |"; !strings.Contains(string(b), want) {
		t.Errorf("design/brand/visual-identity.md does not contain %q", want)
	}
}
