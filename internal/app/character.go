package app

import (
	"slices"
	"strings"

	characters "github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// character is the character the portrait is drawn as, which the character
// panel edits: pdx-parser-go's, with what of the portrait has to be drawn
// again since it last was.
type character struct {
	*characters.Character

	// changed is set when a morph gene or the age has changed since the
	// portrait was last morphed, partsChanged when an accessory gene has,
	// which may draw the head with other parts, and coloursChanged when a
	// colour gene has.
	changed, partsChanged, coloursChanged bool
}

// newCharacter lists the genes of the folders, set as a DNA has them, for a
// sex. drawable are the attributes that morph the portrait's models.
func newCharacter(all *genes.Genes, sex genes.Sex, dna *genes.DNA, drawable []string) *character {
	c := &character{Character: characters.New(all, sex, dna)}
	c.SetDrawable(drawable)
	c.RefreshIdle()
	c.redress()

	return c
}

// reset sets every gene as a DNA has it, and keeps the DNA as what the
// character started from; see pdx-parser-go's Character.Reset.
func (c *character) reset(dna *genes.DNA) {
	c.Reset(dna)
	c.redress()
}

// resetGene sets one gene back to what the character started from, or
// neutral where that does not give it.
func (c *character) resetGene(key string) {
	if !c.ResetGene(key) {
		return
	}

	switch {
	case slices.ContainsFunc(c.Morphs, func(m characters.Morph) bool { return m.Gene.Key == key }):
		c.changed = true
	case slices.ContainsFunc(c.Accessories, func(a characters.Accessory) bool { return a.Gene.Key == key }):
		c.partsChanged = true
	default:
		c.coloursChanged = true
	}
}

// redress has the portrait drawn again as the character is now: its parts,
// its morphs and its colours, any of which a portrait modifier may change.
func (c *character) redress() {
	c.changed, c.partsChanged, c.coloursChanged = true, true, true
}

// templatesOf names the templates some morph genes are at, by their keys,
// which is what tells apart what they move.
func (c *character) templatesOf(keys []string) string {
	var names []string

	for _, morph := range c.Morphs {
		if slices.Contains(keys, morph.Gene.Key) {
			names = append(names, morph.Gene.Templates[morph.Template].Name)
		}
	}

	return strings.Join(names, ",")
}

// listed counts the genes the character panel lists.
func (c *character) listed() int {
	count := len(c.Morphs) + len(c.Colours)

	for _, accessory := range c.Accessories {
		if !accessory.Hidden {
			count++
		}
	}

	return count
}

// lists reports whether the character panel lists any gene under a category,
// by its position. A category the game has no gene of is left out, such as
// Props in a game without a props gene, and Other when every gene is known.
func (c *character) lists(category int) bool {
	for _, colour := range c.Colours {
		if colour.Category == category {
			return true
		}
	}

	for _, morph := range c.Morphs {
		if morph.Category == category {
			return true
		}
	}

	for _, accessory := range c.Accessories {
		if !accessory.Hidden && accessory.Category == category {
			return true
		}
	}

	return false
}

// morphKeys are the keys of the morph genes of a category, by its position,
// which pointing at the category highlights the change of.
func (c *character) morphKeys(category int) []string {
	var keys []string

	for _, morph := range c.Morphs {
		if morph.Category == category {
			keys = append(keys, morph.Gene.Key)
		}
	}

	return keys
}

// morphOrder are the positions of the morph genes in the order the panel
// lists them: by category, in the order the catalogue gives them, and those
// it does not know in the order of the files.
func (c *character) morphOrder() []int {
	order := make([]int, len(c.Morphs))
	for index := range order {
		order[index] = index
	}

	slices.SortStableFunc(order, func(a, b int) int {
		return characters.Order(c.Morphs[a].Gene.Key, c.Morphs[b].Gene.Key)
	})

	return order
}
