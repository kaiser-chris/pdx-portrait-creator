package app

import (
	"slices"
	"testing"

	characters "github.com/kaiser-chris/pdx-parser-go/character"
)

// A strength is shown from -100 to 100 around the middle a neutral DNA leaves
// a gene at, as a label that holds no verb of a format.
func TestSigned(t *testing.T) {
	for value, want := range map[int]string{0: "-100", 127: "0", 128: "0", 140: "+10", 255: "+100"} {
		if got := signed(value); got != want {
			t.Errorf("signed(%d) = %q, want %q", value, got, want)
		}
	}
}

// The search of a list of templates finds them by any part of the names the
// game gives them, whatever the case, and an empty one finds them all.
func TestMatching(t *testing.T) {
	names := []string{"no_hairstyles", "arabic_hairstyles", "european_hairstyles", "Arabian_test"}

	for _, test := range []struct {
		search string
		want   []int
	}{
		{"", []int{0, 1, 2, 3}},
		{"  ", []int{0, 1, 2, 3}},
		{"arab", []int{1, 3}},
		{"EURO", []int{2}},
		{"styles", []int{0, 1, 2}},
		{"nothing", nil},
	} {
		if got := matching(names, test.search); !slices.Equal(got, test.want) {
			t.Errorf("matching %q = %v, want %v", test.search, got, test.want)
		}
	}
}

// A category is listed only where the character has a gene in it: the
// colours, a morph gene, or an accessory gene that is not hidden.
func TestListedCategories(t *testing.T) {
	head, props, colours, hair := 0, 0, 0, 0

	for index, category := range categories {
		switch category.id {
		case "head":
			head = index
		case "props":
			props = index
		case characters.CategoryColours:
			colours = index
		case "hair":
			hair = index
		}
	}

	c := &character{Character: &characters.Character{
		Morphs:      []characters.Morph{{Category: head}},
		Accessories: []characters.Accessory{{Category: hair}, {Category: props, Hidden: true}},
		Colours:     []characters.Colour{{Category: colours}},
	}}

	for index, category := range categories {
		want := index == head || index == hair || index == colours
		if got := c.lists(index); got != want {
			t.Errorf("%s listed %v, want %v", category.id, got, want)
		}
	}
}
