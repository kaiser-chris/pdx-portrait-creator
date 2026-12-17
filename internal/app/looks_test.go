package app

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// lookGroups are groups of portrait modifiers as the games write them: clothes
// with a fallback, a group the game always applies at a weight no condition
// changes, a group of conditional modifiers, and one only animations use.
func lookGroups(t *testing.T) database.Table[genes.ModifierGroup] {
	t.Helper()

	collector := &report.Collector{}
	table := genes.ReadModifiers(script.Parse(`
clothes = {
	usage = game
	fallback = default_clothes
	priority = 1
	default_clothes = { dna_modifiers = { accessory = { mode = add gene = outfits template = peasant_outfits value = 0.5 } } weight = { base = 1 } }
	coat = { dna_modifiers = { accessory = { mode = add gene = coats template = european_coats value = 1 } } weight = { base = 0 modifier = { add = 10 is_ruler = yes } } }
}
special_shrink_body = {
	usage = game
	shrink_body = { dna_modifiers = { morph = { mode = add gene = gene_shrink_body template = shrink_all value = 1 } } weight = { base = 10 } }
}
headgear = {
	usage = game
	priority = 3
	top_hat = { dna_modifiers = { accessory = { mode = add gene = headgear template = top_hats value = 1 } } weight = { base = 0 modifier = { add = 10 is_ruler = yes } } }
}
animations_props = {
	usage = none
	saber = { dna_modifiers = { accessory = { mode = add gene = props template = sabers value = 1 } } }
}
`), folders.File{Relative: "gfx/portraits/portrait_modifiers/test.txt", Path: "test.txt", Source: "test"}, collector)

	for _, diagnostic := range collector.Diagnostics {
		t.Errorf("unexpected: %s", diagnostic)
	}

	return table
}

// names are the names of modifiers.
func names(modifiers []*genes.PortraitModifier) []string {
	var found []string
	for _, modifier := range modifiers {
		found = append(found, modifier.Name)
	}

	return found
}
