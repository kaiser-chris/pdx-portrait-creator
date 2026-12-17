package app

import (
	characters "github.com/kaiser-chris/pdx-parser-go/character"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/gui"
)

// The character panel lists the genes under the categories of the catalogue
// of pdx-parser-go's character package, by the names it gives them, each
// category with an icon of its own. A gene the catalogue does not know, such
// as one a mod adds, is listed under Other by its key.

// category is one group of genes in the character panel: what the panel
// remembers it by, and the name and the icon it shows.
type category struct {
	id, name, icon string
}

// categoryIcons are the icons of the categories, by their ids.
var categoryIcons = map[string]string{
	"head":                     gui.IconHead,
	"forehead":                 gui.IconBrows,
	"eyes":                     gui.IconEyes,
	"nose":                     gui.IconNose,
	"cheeks":                   gui.IconCheeks,
	"mouth":                    gui.IconMouth,
	"jaw":                      gui.IconJaw,
	"ears":                     gui.IconEars,
	"body":                     gui.IconBody,
	"ageing":                   gui.IconAgeing,
	"hair":                     gui.IconHair,
	"props":                    gui.IconProps,
	characters.CategoryColours: gui.IconColours,
	characters.CategoryOther:   gui.IconCategory,
}

// categories are the categories of the character panel, in the order of the
// catalogue, which their positions are those of. A category the catalogue
// gains is shown with the icon of Other until it is given one of its own.
var categories = func() []category {
	var listed []category

	for _, catalogued := range characters.Categories() {
		icon, ok := categoryIcons[catalogued.ID]
		if !ok {
			icon = gui.IconCategory
		}

		listed = append(listed, category{id: catalogued.ID, name: catalogued.Name, icon: icon})
	}

	return listed
}()
