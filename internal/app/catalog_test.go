package app

import (
	"slices"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// alike are the genes of Europa Universalis 5 and Crusader Kings 3 that are
// Victoria 3's under another key, by their key, which share its name: a game
// has only one of them, so the panel never shows both.
var alike = map[string]string{
	"gene_eye_spacing":         "gene_eye_distance",
	"gene_eye_open":            "gene_eye_shut",
	"gene_mouth_lower_lip_pad": "gene_mouth_lower_lip_pads",
	"poses_height":             "gene_height",
	"gene_aging_eyes":          "gene_old_eyes",
	"gene_aging_forehead":      "gene_old_forehead",
	"gene_aging_mouth":         "gene_old_mouth",
	"hair_styles":              "hairstyles",
	"eyes":                     "eye_accessory",
	"eyelashes":                "eye_lashes_accessory",
	"mouth_inside":             "teeth_accessory",

	// Crusader Kings 3's.
	"face_detail_temple_def":             "gene_temple_def",
	"gene_bs_forehead_brow_width":        "gene_forehead_brow_width",
	"gene_bs_forehead_brow_forward":      "gene_forehead_brow_forward",
	"gene_bs_forehead_brow_curve":        "gene_forehead_brow_curve",
	"gene_bs_forehead_brow_inner_height": "gene_forehead_brow_inner_height",
	"gene_bs_forehead_brow_outer_height": "gene_forehead_brow_outer_height",
	"gene_bs_eye_size":                   "gene_eye_size",
	"face_detail_eye_socket":             "gene_eye_socket",
	"gene_bs_eye_upper_lid_size":         "gene_eye_upper_lid_size",
	"face_detail_eye_lower_lid_def":      "gene_eye_lower_lid_def",
	"gene_bs_eye_fold_shape":             "gene_eye_fold_shape",
	"eyelashes_accessory":                "eye_lashes_accessory",
	"gene_bs_nose_size":                  "gene_nose_size",
	"gene_bs_nose_length":                "gene_nose_length",
	"gene_bs_nose_height":                "gene_nose_height",
	"gene_bs_nose_forward":               "gene_nose_forward",
	"gene_bs_nose_ridge_angle":           "gene_nose_ridge_angle",
	"gene_bs_nose_ridge_width":           "gene_nose_ridge_width",
	"face_detail_nose_ridge_def":         "gene_nose_ridge_def",
	"gene_bs_nose_tip_width":             "gene_nose_tip_width",
	"gene_bs_nose_tip_angle":             "gene_nose_tip_angle",
	"gene_bs_nose_tip_forward":           "gene_nose_tip_forward",
	"face_detail_nose_tip_def":           "gene_nose_tip_def",
	"gene_bs_nose_nostril_width":         "gene_nose_nostril_width",
	"gene_bs_nose_nostril_height":        "gene_nose_nostril_height",
	"gene_bs_cheek_height":               "gene_cheek_height",
	"gene_bs_cheek_width":                "gene_cheek_width",
	"gene_bs_cheek_forward":              "gene_cheek_forward",
	"face_detail_cheek_fat":              "gene_cheek_fat",
	"face_detail_cheek_def":              "gene_cheek_def",
	"gene_bs_mouth_upper_lip_full":       "gene_mouth_upper_lip_full",
	"gene_bs_mouth_upper_lip_width":      "gene_mouth_upper_lip_width",
	"gene_bs_mouth_upper_lip_def":        "gene_mouth_upper_lip_def",
	"gene_bs_mouth_lower_lip_full":       "gene_mouth_lower_lip_full",
	"gene_bs_mouth_lower_lip_width":      "gene_mouth_lower_lip_width",
	"gene_bs_mouth_lower_lip_def":        "gene_mouth_lower_lip_def",
	"gene_bs_mouth_lower_lip_pad":        "gene_mouth_lower_lip_pad",
	"gene_bs_mouth_philtrum_width":       "gene_mouth_philtrum_width",
	"gene_bs_mouth_philtrum_def":         "gene_mouth_philtrum_def",
	"gene_bs_mouth_philtrum_shape":       "gene_mouth_philtrum_shape",
	"gene_bs_jaw_def":                    "gene_jaw_def",
	"face_detail_chin_def":               "gene_chin_def",
	"gene_bs_ear_size":                   "gene_ear_size",
	"gene_bs_ear_angle":                  "gene_ear_angle",
	"gene_bs_ear_outward":                "gene_ear_out",
	"gene_bs_ear_inner_shape":            "gene_ear_inner_shape",
	"complexion":                         "gene_complexion",
}

// Every gene the catalogue knows is in one category, under a name of its
// own there but for the genes alike, and Other and Colours are where the
// panel expects them.
func TestCatalogue(t *testing.T) {
	seen := map[string]string{}

	for _, category := range categories {
		names := map[string]string{}

		for _, gene := range category.genes {
			if other, ok := seen[gene.key]; ok {
				t.Errorf("%s is in %s and %s", gene.key, other, category.id)
			}

			if other, ok := names[gene.name]; ok && alike[gene.key] != other && alike[other] != gene.key {
				t.Errorf("%s is named %q twice", category.id, gene.name)
			}

			seen[gene.key], names[gene.name] = category.id, gene.key
		}
	}

	index := newCatalogue()

	if category, name := index.place("gene_nose_size"); categories[category].id != "nose" || name != "Nose Size" {
		t.Errorf("gene_nose_size is %s %q", categories[category].id, name)
	}

	// A gene the catalogue does not know, such as a mod's, is Other, by its
	// key.
	if category, name := index.place("gene_mod_freckles"); categories[category].id != categoryOther || name != "gene_mod_freckles" {
		t.Errorf("gene_mod_freckles is %s %q", categories[category].id, name)
	}
}

// The keys of the game's files are shown as words.
func TestFriendly(t *testing.T) {
	for key, want := range map[string]string{
		"european_hairstyles":   "European Hairstyles",
		"male_hair_european_01": "Male Hair European 01",
		"abraham_lincoln":       "Abraham Lincoln",
		"":                      "",
		"__odd__key":            "Odd Key",
	} {
		if got := friendly(key); got != want {
			t.Errorf("friendly(%q) = %q, want %q", key, got, want)
		}
	}
}

// A strength is shown from -100 to 100 around the middle a neutral DNA leaves
// a gene at, as a label that holds no verb of a format.
func TestSigned(t *testing.T) {
	for value, want := range map[int32]string{0: "-100", 127: "0", 128: "0", 140: "+10", 255: "+100"} {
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
		case categoryColours:
			colours = index
		case "hair":
			hair = index
		}
	}

	c := &character{
		morphs:      []morphGene{{category: head}},
		accessories: []accessoryGene{{category: hair}, {category: props, hidden: true}},
		colours:     []colourGene{{category: colours}},
	}

	for index, category := range categories {
		want := index == head || index == hair || index == colours
		if got := c.lists(index); got != want {
			t.Errorf("%s listed %v, want %v", category.id, got, want)
		}
	}
}

// A part of the head is listed only where its templates are a choice: the
// game's single eyes, or Europa Universalis 5's dark and light eyes that draw
// the same, are not; eyes a mod adds beside them are.
func TestHiddenParts(t *testing.T) {
	template := func(name string, entities ...string) genes.AccessoryTemplate {
		made := genes.AccessoryTemplate{Name: name}

		for sex := genes.Male; sex <= genes.Girl; sex++ {
			for _, entity := range entities {
				made.Sexes[sex].Choices = append(made.Sexes[sex].Choices, genes.Choice{Weight: 1, Accessory: entity})
			}
		}

		return made
	}

	for _, test := range []struct {
		name string
		gene genes.AccessoryGene
		want bool
	}{
		{"one template", genes.AccessoryGene{Definition: database.Definition{Key: "eye_accessory"}, Templates: []genes.AccessoryTemplate{
			template("normal_eyes", "male_eyes_normal"),
		}}, true},
		{"templates drawing the same", genes.AccessoryGene{Definition: database.Definition{Key: "eyes"}, Templates: []genes.AccessoryTemplate{
			template("all_eyes", "male_eyes"), template("dark_eyes", "male_eyes"), template("light_eyes", "male_eyes"),
		}}, true},
		{"eyes of a mod", genes.AccessoryGene{Definition: database.Definition{Key: "eye_accessory"}, Templates: []genes.AccessoryTemplate{
			template("normal_eyes", "male_eyes_normal"), template("golden_eyes", "male_eyes_golden"),
		}}, false},
		{"no eyes", genes.AccessoryGene{Definition: database.Definition{Key: "eye_accessory"}, Templates: []genes.AccessoryTemplate{
			template("normal_eyes", "male_eyes_normal"), template("no_eyes"),
		}}, false},
		{"not a part of the head", genes.AccessoryGene{Definition: database.Definition{Key: "hairstyles"}, Templates: []genes.AccessoryTemplate{
			template("bald"),
		}}, false},
		{"no templates", genes.AccessoryGene{Definition: database.Definition{Key: "teeth_accessory"}}, true},
	} {
		if got := hiddenPart(&test.gene); got != test.want {
			t.Errorf("%s: hidden %v, want %v", test.name, got, test.want)
		}
	}
}
