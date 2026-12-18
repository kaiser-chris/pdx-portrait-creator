package config

import (
	"os"
	"path/filepath"
	"testing"
)

// What a package kept privately is carried over once, and never over
// settings that are there.
func TestAdopt(t *testing.T) {
	private := t.TempDir()
	store := newTestStore(t)

	// A package that kept nothing leaves nothing.
	if err := store.adopt(filepath.Join(private, "none")); err != nil || len(entries(t, store)) != 0 {
		t.Fatalf("adopting nothing: %v, %v", err, entries(t, store))
	}

	for name, content := range map[string]string{settingsFileName: `{"InterfaceScale":2}`, layoutFileName: "layout"} {
		if err := os.WriteFile(filepath.Join(private, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := store.adopt(private); err != nil {
		t.Fatal(err)
	}

	if settings, err := store.Load(); err != nil || settings.InterfaceScale != 2 || len(entries(t, store)) != 2 {
		t.Errorf("adopted %+v, %v, %v", settings, err, entries(t, store))
	}

	writeSettings(t, store, `{"InterfaceScale":3}`)

	if err := store.adopt(private); err != nil {
		t.Fatal(err)
	}

	if settings, _ := store.Load(); settings.InterfaceScale != 3 {
		t.Errorf("the settings in use were written over: %+v", settings)
	}
}

func entries(t *testing.T, store Store) []os.DirEntry {
	t.Helper()

	found, err := os.ReadDir(filepath.Dir(store.SettingsPath()))
	if err != nil {
		t.Fatal(err)
	}

	return found
}
