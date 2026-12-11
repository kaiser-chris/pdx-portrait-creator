package app

import (
	"maps"

	"github.com/kaiser-chris/pdx-asset-go/render"
	"github.com/kaiser-chris/pdx-parser-go/crusaderkings3"
	"github.com/kaiser-chris/pdx-parser-go/europauniversalis5"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	staged "github.com/kaiser-chris/pdx-parser-go/portrait"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/victoria3"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/game"
)

// assembly is how the game puts a portrait together: the body and the head
// each sex is drawn with, and the joints the head is attached to the body by.
// The games differ in both, and in where they say it. Victoria 3 draws a boy
// with the body of a man and attaches the head at the chest and the
// collarbones; Europa Universalis 5 gives a boy a body of his own and attaches
// the head at the base of the neck; both write it in
// gfx/portraits/portraitsettings.txt. Crusader Kings 3 writes it in the
// portrait type its defines make the default, in common/portrait_types.
type assembly struct {
	staged.Assembly

	// group is the portrait group the nodes of the cameras and the lights
	// are given for, which only Crusader Kings 3 writes by group: the key of
	// its portrait type. It is empty for the other games, whose nodes are
	// all their defaults.
	group string

	// fallback is what is drawn where the files do not say: the assembly of
	// the game itself, so that a portrait never asks for the entities of
	// another game.
	fallback *assembly
}

// victoria3Assembly is Victoria 3's, for folders of Victoria 3 or Europa
// Universalis 5 that do not say, which draws a portrait the way the creator
// always has.
var victoria3Assembly = assembly{Assembly: staged.Assembly{
	Entities: map[string]staged.Entities{
		"male":   {Head: "male_head_entity", Torso: "male_body_entity"},
		"female": {Head: "female_head_entity", Torso: "female_body_entity"},
		"boy":    {Head: "male_head_entity", Torso: "male_body_entity"},
		"girl":   {Head: "female_head_entity", Torso: "female_body_entity"},
	},
	Attachments: headAtTheChest,
	Root:        torsoPart,
}}

// crusaderKings3Assembly is the human portrait type of Crusader Kings 3, for
// its folders that do not say. Its heads are entities of their own, and a boy
// and a girl have bodies of their own.
var crusaderKings3Assembly = assembly{Assembly: staged.Assembly{
	Entities: map[string]staged.Entities{
		"male":   {Head: "head_basic_entity_male", Torso: "male_body_entity"},
		"female": {Head: "head_basic_entity_female", Torso: "female_body_entity"},
		"boy":    {Head: "head_basic_entity_male", Torso: "boy_body_entity"},
		"girl":   {Head: "head_basic_entity_female", Torso: "girl_body_entity"},
	},
	Attachments: headAtTheChest,
	Root:        torsoPart,
}, group: "human"}

// headAtTheChest attaches the head at the chest and the collarbones, as
// Victoria 3 and Crusader Kings 3 do.
var headAtTheChest = []staged.Attachment{{What: headPart, Where: torsoPart, Joints: []staged.JointAttachment{
	{Parent: "bn_sp_thoracic", Child: "head_root"},
	{Parent: "bn_l_clavicle", Child: "bn_h_l_clavicle"},
	{Parent: "bn_r_clavicle", Child: "bn_h_r_clavicle"},
}}}

// The parts of a portrait as the assembly names them.
const (
	headPart  = "head"
	torsoPart = "torso"
)

// loadAssembly reads how a game puts a portrait together, the way that game
// says it. A game whose files do not say is put together as the game itself
// is, which is reported.
func loadAssembly(of game.Game, set *folders.Set) (assembly, report.Diagnostics) {
	switch of {
	case game.CrusaderKings3:
		read, diagnostics := crusaderkings3.LoadAssembly(set)

		// The group is the portrait type's, which the game's defines name;
		// with none read, the nodes are those of the type drawn instead.
		group := read.Key
		if group == "" {
			group = crusaderKings3Assembly.group
		}

		return assembly{Assembly: read.Assembly, group: group, fallback: &crusaderKings3Assembly},
			diagnostics.Filter(report.SeverityWarning)

	case game.EuropaUniversalis5:
		read, diagnostics := europauniversalis5.LoadAssembly(set)

		return assembly{Assembly: read, fallback: &victoria3Assembly}, diagnostics.Filter(report.SeverityWarning)
	}

	read, diagnostics := victoria3.LoadAssembly(set)

	return assembly{Assembly: read, fallback: &victoria3Assembly}, diagnostics.Filter(report.SeverityWarning)
}

// fallbackOf is the assembly drawn where this one does not say. An assembly
// that was never loaded falls back on Victoria 3's, as the creator always
// has.
func (a assembly) fallbackOf() *assembly {
	if a.fallback != nil {
		return a.fallback
	}

	return &victoria3Assembly
}

// entities are the body and the head a sex is drawn with. A boy and a girl
// are drawn as the game draws them, which the genes' settings for children
// and the age presets make a child of, whatever the body.
func (a assembly) entities(sex genes.Sex) (body, head string) {
	entities, ok := a.For(sex.String())
	if !ok || entities.Head == "" || entities.Torso == "" {
		entities, _ = a.fallbackOf().For(sex.String())
	}

	return entities.Torso, entities.Head
}

// links are the joints the head is attached to the body by, the first of
// which seats it, and all of which it follows wherever the body's
// animations take them.
func (a assembly) links() []render.JointLink {
	// Crusader Kings 3 names no root, which is worked out from what is
	// attached to what.
	where := a.RootEntity()
	if where == "" {
		where = torsoPart
	}

	attachment, ok := a.Attachment(headPart, where)
	if !ok || len(attachment.Joints) == 0 {
		attachment, _ = a.fallbackOf().Attachment(headPart, torsoPart)
	}

	links := make([]render.JointLink, 0, len(attachment.Joints))
	for _, joint := range attachment.Joints {
		links = append(links, render.JointLink{Parent: joint.Parent, Child: joint.Child})
	}

	return links
}

// palettesOf are the palettes the colours of a portrait are picked from, by
// what each colours: those the assembly names, as Crusader Kings 3's portrait
// types do, and palettePaths for those it does not. The palettes of how the
// colours shine, the assembly's Properties, are not drawn with.
func palettesOf(a assembly) map[string]string {
	paths := maps.Clone(palettePaths)

	for what, path := range map[string]string{"skin": a.Colors.Skin, "hair": a.Colors.Hair, "eye": a.Colors.Eye} {
		if path != "" {
			paths[what] = path
		}
	}

	return paths
}
