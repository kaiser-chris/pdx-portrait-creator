package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUniqueExportPath(t *testing.T) {
	folder := t.TempDir()

	first := uniqueExportPath(folder, "dna:lincoln", "front")
	if want := filepath.Join(folder, "dna_lincoln_front.png"); first != want {
		t.Fatalf("proposed %s, want %s", first, want)
	}

	if err := os.WriteFile(first, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if second, want := uniqueExportPath(folder, "dna:lincoln", "front"), filepath.Join(folder, "dna_lincoln_front_1.png"); second != want {
		t.Errorf("proposed %s next to the first, want %s", second, want)
	}
}

func TestWithPNGExtension(t *testing.T) {
	for path, want := range map[string]string{"a": "a.png", "a.png": "a.png", "a.PNG": "a.PNG", "a.jpg": "a.jpg.png"} {
		if got := withPNGExtension(path); got != want {
			t.Errorf("withPNGExtension(%q) = %q, want %q", path, got, want)
		}
	}
}
