package app

import (
	"slices"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// What is played is dressed as the engine's _animations.info says: the
// default by what is written beside it, a variant by its own blocks and
// packs, the first without a trigger taken, or by the set's where it writes
// none, every set of modifiers apart, and with force = yes the set's beside
// the variant's own.
func TestAnimationModifiers(t *testing.T) {
	collector := &report.Collector{}
	sets := genes.ReadAnimations(script.Parse(`
council = {
	default = {
		default = { head = "council" torso = "council" }
		portrait_modifier = {
			trigger = { is_ruler = yes }
			animations_props = scroll
		}
		undressed = { animation = { head = "a" torso = "a" } }
		armed = {
			animation = { head = "a" torso = "a" }
			portrait_modifier = { trigger = { is_ruler = yes } animations_props = golden_sword }
			portrait_modifier_pack = swords
			portrait_modifier_set = { portrait_modifier = { animations = decal } }
		}
		missing = {
			animation = { head = "a" torso = "a" }
			portrait_modifier_pack = no_such_pack
		}
	}
}
forced = {
	default = {
		force = yes
		default = { head = "council" torso = "council" }
		portrait_modifier = { animations = decal }
		armed = {
			animation = { head = "a" torso = "a" }
			portrait_modifier_pack = swords
		}
	}
}
`), folders.File{Relative: "gfx/portraits/portrait_animations/test.txt", Path: "test.txt", Source: "test"}, collector)

	packs := genes.ReadModifierPacks(script.Parse(`
swords = {
	portrait_modifier = { trigger = { culture = norse } animations_props = norse_sword }
	portrait_modifier = { animations_props = western_sword }
}
`), folders.File{Relative: "gfx/portraits/portrait_animations/test.modifierpack", Path: "test.modifierpack", Source: "test"}, collector)

	for _, diagnostic := range collector.Diagnostics {
		t.Fatalf("unexpected diagnostic: %s", diagnostic)
	}

	playing := animating{sets: sets, packs: packs}

	for _, test := range []struct {
		set, variant string
		want         []string
	}{
		{"council", "", []string{"scroll"}},
		{"council", "undressed", []string{"scroll"}},
		{"council", "armed", []string{"western_sword", "decal"}},
		{"council", "missing", nil},
		{"forced", "armed", []string{"western_sword", "decal"}},
	} {
		playing.chosen, playing.variant = test.set, test.variant

		var got []string
		for _, choice := range playing.modifiers(genes.Male) {
			got = append(got, choice.Modifier)
		}

		if !slices.Equal(got, test.want) {
			t.Errorf("%s %q is dressed by %v, want %v", test.set, test.variant, got, test.want)
		}
	}

	playing.none = true
	if got := playing.modifiers(genes.Male); len(got) != 0 {
		t.Errorf("playing nothing is dressed by %v", got)
	}
}
