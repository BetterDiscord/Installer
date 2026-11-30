package discord

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveResourcesNestedMacLayout(t *testing.T) {
	base := t.TempDir()
	res := filepath.Join(base, "app-0.0.424", "Discord.app", "Contents", "Resources")
	if err := os.MkdirAll(res, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(res, "app.asar"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, proposed := range []string{base, filepath.Join(base, "app-0.0.424")} {
		if got := resolveResources(proposed); got != res {
			t.Errorf("resolveResources(%q) = %q, want %q", proposed, got, res)
		}
	}
}
