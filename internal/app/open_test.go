package app

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/config"
)

// The command line names a file or gives a DNA string, and a file that is
// not there is told from a string rather than taken for one.
func TestParseArguments(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "ned kelly.json")

	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	long := strings.Repeat("ab/+", 500)

	tests := []struct {
		name      string
		arguments []string
		want      *Opening
		usage     bool
		problem   string
	}{
		{name: "nothing"},
		{name: "a file", arguments: []string{path}, want: &Opening{name: "ned kelly", text: "{}", age: -1}},
		{name: "a string", arguments: []string{"--sex", "girl", "--age", "9", long}, want: &Opening{text: long, sex: "girl", age: 9}},
		{name: "a missing file", arguments: []string{filepath.Join(folder, "gone.json")}, problem: "is not there"},
		{name: "a folder", arguments: []string{folder}, problem: ""},
		{name: "two", arguments: []string{path, path}, usage: true},
		{name: "no sex", arguments: []string{"--sex", "dog", path}, usage: true},
		{name: "no flag", arguments: []string{"--what"}, usage: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParseArguments(test.arguments, io.Discard)

			if errors.Is(err, ErrUsage) != test.usage {
				t.Fatalf("err = %v, want it to be of the usage: %v", err, test.usage)
			}

			if test.want == nil {
				if got != nil || (len(test.arguments) > 0 && err == nil) || (test.problem != "" && !strings.Contains(err.Error(), test.problem)) {
					t.Errorf("got %+v, %v", got, err)
				}

				return
			}

			if err != nil || got == nil || *got != *test.want {
				t.Errorf("got %+v, %v, want %+v", got, err, test.want)
			}
		})
	}
}

// A working file of pdx-portrait is read with its sex, age and looks, colours
// as places in the palette, and named after the file where that can be a key.
func TestReadWorkingFile(t *testing.T) {
	opening := Opening{name: "ned_kelly", age: -1, text: "\uFEFF" + `{
		"format": 1, "game": "Victoria 3", "notes": "ignored", "sex": "female", "age": 29,
		"genes": {"hair_color": [208, 232], "gene_nose": ["large", 150]},
		"looks": {"clothes": "default_clothes"}}`}

	found, err := opening.read(pastedGenes(t), "Victoria 3")
	if err != nil {
		t.Fatal(err)
	}

	if found.identifier != "ned_kelly" || found.sex != genes.Female || found.age != 29 || found.looks["clothes"] != "default_clothes" {
		t.Errorf("found %+v", found)
	}

	if nose, _ := found.dna.Dominant("gene_nose"); nose.Template != "large" || nose.Value != 150 {
		t.Errorf("the nose is %+v", nose)
	}

	if hair, _ := found.dna.Dominant("hair_color"); hair.Value != 208 || hair.Second != 232 {
		t.Errorf("the hair is %+v", hair)
	}

	// What the command line says wins.
	opening.name, opening.sex, opening.age = "ned kelly", "boy", 400

	if found, err = opening.read(pastedGenes(t), "Victoria 3"); err != nil || found.identifier != "" || found.sex != genes.Boy || found.age != 100 {
		t.Errorf("found %+v, %v", found, err)
	}
}

// Anything else the clipboard is read for opens as well, and what cannot be
// opened says why.
func TestReadOpening(t *testing.T) {
	all := pastedGenes(t)

	found, err := (&Opening{text: stringOf(1, 2, 3, 4, 1, 50, 0, 60), age: 30}).read(all, "Victoria 3")
	if err != nil || found.identifier != "" || found.age != 30 || found.sex != genes.Male {
		t.Errorf("a string: %+v, %v", found, err)
	}

	for _, test := range []struct{ name, text, why string }{
		{"words", "a portrait of my uncle", "no DNA"},
		{"a string of other genes", stringOf(1, 2, 3, 4, 1, 50, 0, 60, 0, 0, 0, 0), "other genes"},
		{"half a file", `{"genes": {`, "not a working file"},
		{"another object", `{"a": 1}`, "no genes"},
		{"a newer file", `{"format": 9, "genes": {"g": ["a", 1]}}`, "newer"},
		{"another game", `{"game": "Crusader Kings 3", "genes": {"g": ["a", 1]}}`, "Crusader Kings 3"},
		{"a strange gene", `{"genes": {"g": ["a", "b"]}}`, "the gene g"},
		{"a short gene", `{"genes": {"g": [1]}}`, "the gene g"},
	} {
		if _, err := (&Opening{text: test.text, age: -1}).read(all, "Victoria 3"); err == nil || !strings.Contains(err.Error(), test.why) {
			t.Errorf("%s: %v, want it to say %q", test.name, err, test.why)
		}
	}
}

// Where the application is stays in the settings through a save of the
// settings window, and nothing else of them is lost by remembering it.
func TestRememberExecutable(t *testing.T) {
	application := newSettingsApp(t, &config.Settings{
		Folders:      []config.Folder{{Name: "game", Path: "C:/game"}},
		ExportFolder: "C:/out",
	})

	application.rememberExecutable("")

	if fileExists(application.store.SettingsPath()) && application.settings.Executable != "" {
		t.Error("no path was remembered as one")
	}

	application.rememberExecutable("C:/new/pdx-portrait-creator.exe")
	application.state.interfaceScale = 2
	application.saveSettings()

	stored, err := application.store.Load()
	if err != nil {
		t.Fatal(err)
	}

	if stored.Executable != "C:/new/pdx-portrait-creator.exe" || stored.ExportFolder != "C:/out" || len(stored.Folders) != 1 || stored.InterfaceScale != 2 {
		t.Errorf("stored %+v", stored)
	}
}
