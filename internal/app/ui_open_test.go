//go:build uitest

package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	characters "github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// openIn starts the application on a game with a character to open, and
// steps it until the character is drawn.
func openIn(t *testing.T, game string, arguments ...string) *App {
	t.Helper()

	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)

	opening, err := ParseArguments(arguments, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	settings := fmt.Sprintf(`{"Folders":[{"Name":"game","Path":%q}],"InterfaceScale":1}`, game)

	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}

	application, err := New(Options{ConfigDir: dir, Hidden: true, Opening: opening})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(application.Close)
	waitForPortrait(t, application)

	// A woman is loaded anew over the man the application starts with.
	waitForPortrait(t, application)

	if application.portrait.problem != nil || !application.portrait.loaded() {
		t.Fatalf("the portrait could not be loaded: %v", application.portrait.problem)
	}

	waitForRebuild(t, application)

	return application
}

// The application started with a working file of pdx-portrait shows its
// character in the place of the welcome screen: of its sex, age and looks,
// with its genes, to be saved under the name of the file. Its DNA string opens
// as the same DNA again, and a file that is no character leaves the welcome
// screen up with a word on why.
func TestOpenedWithACharacter(t *testing.T) {
	game := os.Getenv("PDX_GAME_DIR")
	if game == "" {
		t.Skip("set PDX_GAME_DIR to the game folder to run this test")
	}

	// Each subtest has a window of its own, on the thread it runs on.

	folder := t.TempDir()
	path := filepath.Join(folder, "mara_dna.json")

	write := func(content string) {
		t.Helper()

		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var text string

	nose := ""

	t.Run("a working file", func(t *testing.T) {
		// The game's own nose, at a template of its own.
		plain := openIn(t, game)
		nose = installedOf(plain.portrait.Data.Game).nose
		morph := morphOf(t, plain.portrait.character, nose)

		if !plain.state.welcome {
			t.Error("started with nothing to open, the welcome screen is not up")
		}

		write(fmt.Sprintf(`{"format": 1, "game": %q, "sex": "female", "age": 29,
			"genes": {"hair_color": [200, 210], %q: [%q, 201]}, "looks": {"clothes": "", "no_such_group": "x"}}`,
			plain.portrait.Data.Game.String(), nose, morph.Gene.Templates[0].Name))
	})

	t.Run("opened", func(t *testing.T) {
		application := openIn(t, game, path)
		p := application.portrait

		if application.state.welcome || p.Sex != genes.Female || p.character.Sex != genes.Female || p.character.Age != 29 {
			t.Errorf("welcome %v, sex %v and %v, age %d", application.state.welcome, p.Sex, p.character.Sex, p.character.Age)
		}

		if p.basis.kind != basisOpened || p.basis.identifier != "mara_dna" || p.basis.file != nil || !application.canSave() {
			t.Errorf("basis %+v, can save %v", p.basis, application.canSave())
		}

		if got := morphOf(t, p.character, nose).Value; got != 201 {
			t.Errorf("the nose is at %d, want 201", got)
		}

		if picked, ok := p.character.Looks.Picked("clothes"); !ok || picked != "" || !p.character.Looks.Dressed {
			t.Errorf("clothes %q, %v, dressed %v", picked, ok, p.character.Looks.Dressed)
		}

		text = application.dnaString(p.character.DNA())
	})

	t.Run("a DNA string", func(t *testing.T) {
		application := openIn(t, game, "--sex", "female", "--age", "41", text)
		p := application.portrait

		if p.Sex != genes.Female || p.character.Age != 41 || p.basis.identifier != "" {
			t.Errorf("sex %v, age %d, basis %+v", p.Sex, p.character.Age, p.basis)
		}

		if again := application.dnaString(p.character.DNA()); again != text {
			t.Errorf("the string opened as another DNA:\n%s\nwant\n%s", again, text)
		}
	})

	t.Run("no character", func(t *testing.T) {
		write(`{"a": 1}`)

		application := openIn(t, game, path)

		if !application.state.welcome || !application.state.statusError || application.portrait.character.Age != characters.DefaultAge {
			t.Errorf("welcome %v, status %q", application.state.welcome, application.state.status)
		}
	})
}
