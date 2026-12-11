package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
)

// layout makes a folder holding the given files and folders, the latter
// written with a trailing slash.
func layout(t *testing.T, entries ...string) string {
	t.Helper()

	root := t.TempDir()

	for _, entry := range entries {
		path := filepath.Join(root, filepath.FromSlash(entry))

		if entry[len(entry)-1] == '/' {
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatal(err)
			}

			continue
		}

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func TestDetect(t *testing.T) {
	cases := []struct {
		name    string
		entries []string
		sub     string
		want    Game
	}{
		{"victoria", []string{"common/genes/", "gfx/portraits/"}, "", Victoria3},
		{"victoria with gfx only", []string{"gfx/models/"}, "", Victoria3},
		{"europa", []string{"in_game/common/genes/", "main_menu/gfx/", "loading_screen/gfx/"}, "", EuropaUniversalis5},
		{"europa mod with one layer", []string{"in_game/gfx/portraits/"}, "", EuropaUniversalis5},

		// Crusader Kings 3 keeps the assets of its tweaker in a folder that
		// passes for a layer, which must not make it Europa Universalis 5.
		{"crusader", []string{
			"common/portrait_types/", "gfx/portraits/trait_portrait_modifiers/",
			"gfx/portraits/customization_rules/", "tweakergui_assets/gfx/",
		}, "", CrusaderKings3},
		{"crusader mod with portrait types", []string{"common/portrait_types/"}, "", CrusaderKings3},
		{"crusader mod with trait modifiers", []string{"gfx/portraits/trait_portrait_modifiers/"}, "", CrusaderKings3},
		{"crusader mod with titles", []string{"common/landed_titles/"}, "", CrusaderKings3},
		{"crusader mod by its descriptor", []string{"descriptor.mod", "common/genes/"}, "", CrusaderKings3},

		// An install folder keeps the game in a folder called game.
		{"victoria install", []string{"game/common/", "binaries/"}, "", Victoria3},
		{"europa install", []string{"game/in_game/common/", "binaries/"}, "", EuropaUniversalis5},
		{"crusader install", []string{"game/common/portrait_types/", "jomini/"}, "", CrusaderKings3},

		// A folder that marks a root, picked by mistake for the root.
		{"crusader common picked", []string{"common/portrait_types/"}, "common", CrusaderKings3},
		{"victoria gfx picked", []string{"common/", "gfx/"}, "gfx", Victoria3},

		{"empty", nil, "", Unknown},
		{"no game files", []string{"music/"}, "", Unknown},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			path := layout(t, test.entries...)
			if test.sub != "" {
				path = filepath.Join(path, test.sub)
			}

			if got := Detect(path); got != test.want {
				t.Errorf("Detect = %v, want %v", got, test.want)
			}
		})
	}

	if got := Detect(""); got != Unknown {
		t.Errorf("Detect(\"\") = %v, want Unknown", got)
	}

	if got := Detect(filepath.Join(t.TempDir(), "missing")); got != Unknown {
		t.Errorf("Detect(missing) = %v, want Unknown", got)
	}
}

func TestOf(t *testing.T) {
	victoria := layout(t, "common/genes/", "gfx/portraits/")
	europa := layout(t, "in_game/common/genes/")
	crusader := layout(t, "common/portrait_types/")
	plainMod := layout(t, "common/dna_data/")

	cases := []struct {
		name  string
		paths []string
		want  Game
	}{
		{"nothing", nil, Victoria3},
		{"unusable", []string{"", filepath.Join(t.TempDir(), "missing")}, Victoria3},
		{"victoria", []string{victoria}, Victoria3},
		{"victoria and a mod", []string{victoria, plainMod}, Victoria3},

		// A mod that gives no sign of its game reads as the game beneath it.
		{"europa and a mod", []string{europa, plainMod}, EuropaUniversalis5},
		{"crusader and a mod", []string{crusader, plainMod}, CrusaderKings3},

		// The last folder that names a game decides.
		{"europa then crusader", []string{europa, crusader}, CrusaderKings3},
		{"crusader then europa", []string{crusader, europa, plainMod}, EuropaUniversalis5},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := Of(test.paths); got != test.want {
				t.Errorf("Of = %v, want %v", got, test.want)
			}
		})
	}
}

func TestOfSet(t *testing.T) {
	if got := OfSet(nil); got != Victoria3 {
		t.Errorf("OfSet(nil) = %v, want Victoria 3", got)
	}

	// The set resolves an install folder to its game folder, and lists the
	// downloadable content after the game, which says nothing of the game.
	install := layout(t, "game/in_game/common/genes/", "game/dlc/dlc001/in_game/gfx/", "binaries/")
	mod := layout(t, "common/dna_data/")

	set := folders.Open([]folders.Source{{Name: "game", Path: install}, {Name: "mod", Path: mod}})
	if got := OfSet(set); got != EuropaUniversalis5 {
		t.Errorf("OfSet(europa install, mod) = %v, want Europa Universalis 5", got)
	}
}

// TestDetectInstall checks the detection against a real installation, given
// as for the other tests against one, and against its install folder above.
func TestDetectInstall(t *testing.T) {
	dir := os.Getenv("PDX_GAME_DIR")
	if dir == "" {
		t.Skip("PDX_GAME_DIR is not set")
	}

	game := Detect(dir)
	if game == Unknown {
		t.Fatalf("Detect(%q) = Unknown", dir)
	}

	if filepath.Base(filepath.Clean(dir)) == "game" {
		if got := Detect(filepath.Dir(filepath.Clean(dir))); got != game {
			t.Errorf("Detect(install folder) = %v, want %v as for its game folder", got, game)
		}
	}

	t.Logf("%s is %v", dir, game)
}

func TestString(t *testing.T) {
	for game, want := range map[Game]string{
		Unknown:            "Unknown",
		Victoria3:          "Victoria 3",
		EuropaUniversalis5: "Europa Universalis 5",
		CrusaderKings3:     "Crusader Kings 3",
	} {
		if got := game.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", game, got, want)
		}
	}
}
