package app

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/genes"
	staged "github.com/kaiser-chris/pdx-parser-go/portrait"
)

// The palettes an assembly names are drawn with, and the usual ones where it
// names none.
func TestPalettesOf(t *testing.T) {
	named := assembly{Assembly: staged.Assembly{Colors: staged.Palettes{Hair: "gfx/portraits/elf_hair_palette.dds"}}}

	paths := palettesOf(named)
	if paths["hair"] != "gfx/portraits/elf_hair_palette.dds" || paths["skin"] != palettePaths["skin"] || paths["eye"] != palettePaths["eye"] {
		t.Errorf("palettes = %v, want the named hair and the usual skin and eyes", paths)
	}

	if paths := palettesOf(assembly{}); len(paths) != len(palettePaths) || paths["skin"] != palettePaths["skin"] {
		t.Errorf("palettes of an assembly that names none = %v, want %v", paths, palettePaths)
	}

	// The map of the usual palettes is not changed by an assembly's.
	if palettePaths["hair"] != "gfx/portraits/hair_palette.dds" {
		t.Errorf("palettePaths changed: %v", palettePaths)
	}
}

// A game whose files do not say how a portrait is put together is drawn as
// that game itself is: Crusader Kings 3 never with Victoria 3's entities.
func TestAssemblyFallback(t *testing.T) {
	crusader := assembly{fallback: &crusaderKings3Assembly}

	if body, head := crusader.entities(genes.Boy); body != "boy_body_entity" || head != "head_basic_entity_male" {
		t.Errorf("a boy of Crusader Kings 3 is drawn with %s and %s", body, head)
	}

	if body, head := (assembly{}).entities(genes.Male); body != "male_body_entity" || head != "male_head_entity" {
		t.Errorf("a man of an assembly never loaded is drawn with %s and %s, want Victoria 3's", body, head)
	}

	if links := crusader.links(); len(links) != 3 || links[0].Child != "head_root" {
		t.Errorf("the head of Crusader Kings 3 is attached by %v", links)
	}
}
