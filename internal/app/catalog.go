package app

import (
	"iter"
	"slices"
	"strings"
	"unicode"

	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/gui"
)

// The catalogue sorts the genes into the categories the character panel
// lists them under, and gives each the name the panel shows it by. The game
// files name a gene only by its key, such as gene_forehead_brow_inner_height,
// and group them by nothing a person editing a face would look for, so both
// are kept here, for the genes of Victoria 3, Europa Universalis 5 and Crusader
// Kings 3, which share many keys and name some of the same things
// differently, such as gene_eye_distance and gene_eye_spacing, or Crusader
// Kings 3's gene_bs_nose_size for gene_nose_size. The names of Crusader
// Kings 3's genes follow those its ruler designer shows, worded as the
// others are here, and the categories the group of each gene, split finer.
// A gene the catalogue does not know, such as one a mod adds, is listed
// under Other by its key.

// category is one group of genes in the character panel.
type category struct {
	// id is what the panel remembers the category by, and name and icon
	// what it shows.
	id, name, icon string

	// genes are the keys of the genes in it, in the order they are listed,
	// each with the name it is shown by.
	genes []catalogued
}

// catalogued is a gene the catalogue knows: its key and the name it is shown
// by.
type catalogued struct {
	key, name string
}

// The categories that are not lists of morph genes: the colours of the skin,
// the hair and the eyes, and the genes the catalogue does not know.
const (
	categoryColours = "colours"
	categoryOther   = "other"
)

// categories are the categories of the character panel, in the order it
// lists them. Colours and Other are filled in from the genes themselves.
var categories = []category{
	{id: "head", icon: gui.IconHead, name: "Head", genes: []catalogued{
		{"gene_head_height", "Head Height"},
		{"gene_head_width", "Head Width"},
		{"gene_head_size", "Head Size"},
		{"gene_head_profile", "Profile"},
		{"gene_head_top_height", "Crown Height"},
		{"gene_head_top_width", "Crown Width"},
		{"gene_asian_east", "East Asian Features"},
		{"gene_head_face_forward", "Face Projection"},
		{"gene_skull_height", "Skull Height"},
		{"gene_skull_width", "Skull Width"},
		{"gene_skull_depth", "Skull Depth"},
		{"gene_temple_def", "Temple Definition"},
		{"face_detail_temple_def", "Temple Definition"},
	}},
	{id: "forehead", icon: gui.IconBrows, name: "Forehead & Brows", genes: []catalogued{
		{"gene_forehead_height", "Forehead Height"},
		{"gene_forehead_width", "Forehead Width"},
		{"gene_forehead_angle", "Forehead Slope"},
		{"gene_forehead_roundness", "Forehead Roundness"},
		{"gene_forehead_brow_height", "Brow Height"},
		{"gene_forehead_brow_width", "Brow Width"},
		{"gene_bs_forehead_brow_width", "Brow Width"},
		{"gene_forehead_brow_forward", "Brow Ridge"},
		{"gene_bs_forehead_brow_forward", "Brow Ridge"},
		{"gene_forehead_brow_curve", "Brow Arch"},
		{"gene_bs_forehead_brow_curve", "Brow Arch"},
		{"gene_forehead_brow_inner_height", "Inner Brow Height"},
		{"gene_bs_forehead_brow_inner_height", "Inner Brow Height"},
		{"gene_forehead_brow_outer_height", "Outer Brow Height"},
		{"gene_bs_forehead_brow_outer_height", "Outer Brow Height"},
		{"gene_forehead_brow_angle", "Brow Angle"},
		{"gene_eyebrows_shape", "Eyebrow Shape"},
		{"gene_eyebrows_fullness", "Eyebrow Thickness"},
		{"gene_eyebrows_inner", "Inner Eyebrows"},
		{"gene_eyebrows_outer", "Outer Eyebrows"},
		{"expressions_brow", "Brow Expression"},
		{"expressions_forehead", "Forehead Expression"},
	}},
	{id: "eyes", icon: gui.IconEyes, name: "Eyes", genes: []catalogued{
		{"eye_accessory", "Eye Type"},
		{"eyes", "Eye Type"},
		{"gene_eye_size", "Eye Size"},
		{"gene_bs_eye_size", "Eye Size"},
		{"gene_eye_distance", "Eye Spacing"},
		{"gene_eye_spacing", "Eye Spacing"},
		{"gene_eye_height", "Eye Height"},
		{"gene_eye_angle", "Eye Tilt"},
		{"gene_eye_depth", "Eye Depth"},
		{"gene_eye_forward", "Eye Projection"},
		{"gene_eye_socket", "Eye Socket"},
		{"face_detail_eye_socket", "Eye Socket"},
		{"gene_eye_shut", "Openness"},
		{"gene_eye_open", "Openness"},
		{"gene_eye_upper_lid_size", "Upper Lid Size"},
		{"gene_bs_eye_upper_lid_size", "Upper Lid Size"},
		{"gene_eye_upper_lid_shape", "Upper Lid Shape"},
		{"gene_eye_lower_lid_def", "Lower Lid Definition"},
		{"face_detail_eye_lower_lid_def", "Lower Lid Definition"},
		{"gene_eye_fold_shape", "Lid Fold"},
		{"gene_bs_eye_fold_shape", "Lid Fold"},
		{"gene_eye_fold_droop", "Lid Droop"},
		{"gene_eye_corner_def", "Corner Definition"},
		{"gene_eye_corner_depth_min", "Inner Corner Depth"},
		{"gene_bs_eye_corner_depth", "Corner Depth"},
		{"eyelashes", "Eyelashes"},
		{"eye_lashes_accessory", "Eyelashes"},
		{"eyelashes_accessory", "Eyelashes"},
		{"gene_eyelashes", "Eyeliner"},
		{"expressions_eyes", "Eye Expression"},
	}},
	{id: "nose", icon: gui.IconNose, name: "Nose", genes: []catalogued{
		{"gene_nose_size", "Nose Size"},
		{"gene_bs_nose_size", "Nose Size"},
		{"gene_nose_width", "Nose Width"},
		{"gene_nose_length", "Length"},
		{"gene_bs_nose_length", "Length"},
		{"gene_nose_height", "Height"},
		{"gene_bs_nose_height", "Height"},
		{"gene_nose_forward", "Projection"},
		{"gene_bs_nose_forward", "Projection"},
		{"gene_bs_nose_profile", "Profile"},
		{"gene_nose_curve", "Bridge Curve"},
		{"gene_nose_hawk", "Hooked Bridge"},
		{"gene_nose_ridge_angle", "Bridge Angle"},
		{"gene_bs_nose_ridge_angle", "Bridge Angle"},
		{"gene_nose_ridge_shape", "Bridge Shape"},
		{"gene_nose_ridge_width", "Bridge Width"},
		{"gene_bs_nose_ridge_width", "Bridge Width"},
		{"gene_nose_ridge_def", "Bridge Definition"},
		{"face_detail_nose_ridge_def", "Bridge Definition"},
		{"gene_nose_ridge_def_min", "Bridge Softness"},
		{"gene_nose_root_def", "Root Definition"},
		{"gene_nose_tip_size", "Tip Size"},
		{"gene_nose_tip_width", "Tip Width"},
		{"gene_bs_nose_tip_width", "Tip Width"},
		{"gene_nose_tip_angle", "Tip Angle"},
		{"gene_bs_nose_tip_angle", "Tip Angle"},
		{"gene_nose_tip_forward", "Tip Projection"},
		{"gene_bs_nose_tip_forward", "Tip Projection"},
		{"gene_nose_tip_def", "Tip Definition"},
		{"face_detail_nose_tip_def", "Tip Definition"},
		{"gene_nose_nostril_width", "Nostril Width"},
		{"gene_bs_nose_nostril_width", "Nostril Width"},
		{"gene_nose_nostril_height", "Nostril Height"},
		{"gene_bs_nose_nostril_height", "Nostril Height"},
		{"gene_nose_nostril_angle", "Nostril Flare"},
		{"face_detail_nasolabial", "Nasolabial Folds"},
	}},
	{id: "cheeks", icon: gui.IconCheeks, name: "Cheeks", genes: []catalogued{
		{"gene_cheek_prom", "Cheekbones"},
		{"gene_cheek_height", "Cheek Height"},
		{"gene_bs_cheek_height", "Cheek Height"},
		{"gene_cheek_width", "Cheek Width"},
		{"gene_bs_cheek_width", "Cheek Width"},
		{"gene_cheek_forward", "Cheek Projection"},
		{"gene_bs_cheek_forward", "Cheek Projection"},
		{"gene_cheek_fat", "Cheek Fullness"},
		{"face_detail_cheek_fat", "Cheek Fullness"},
		{"gene_cheek_def", "Cheek Definition"},
		{"face_detail_cheek_def", "Cheek Definition"},
	}},
	{id: "mouth", icon: gui.IconMouth, name: "Mouth", genes: []catalogued{
		{"teeth_accessory", "Teeth"},
		{"mouth_inside", "Teeth"},
		{"gene_mouth_width", "Mouth Width"},
		{"gene_mouth_height", "Mouth Height"},
		{"gene_mouth_forward", "Projection"},
		{"gene_mouth_corner_height", "Corner Height"},
		{"gene_mouth_corner_depth", "Corner Depth"},
		{"gene_mouth_open", "Lips Parted"},
		{"gene_mouth_upper_lip_size", "Upper Lip Size"},
		{"gene_mouth_upper_lip_full", "Upper Lip Fullness"},
		{"gene_bs_mouth_upper_lip_full", "Upper Lip Fullness"},
		{"gene_mouth_upper_lip_width", "Upper Lip Width"},
		{"gene_bs_mouth_upper_lip_width", "Upper Lip Width"},
		{"gene_bs_mouth_upper_lip_profile", "Upper Lip Profile"},
		{"gene_mouth_upper_lip_curve", "Cupid's Bow"},
		{"gene_mouth_upper_lip_shape", "Upper Lip Shape"},
		{"gene_mouth_upper_lip_def", "Upper Lip Definition"},
		{"gene_bs_mouth_upper_lip_def", "Upper Lip Definition"},
		{"gene_mouth_lower_lip_size", "Lower Lip Size"},
		{"gene_mouth_lower_lip_full", "Lower Lip Fullness"},
		{"gene_bs_mouth_lower_lip_full", "Lower Lip Fullness"},
		{"gene_mouth_lower_lip_width", "Lower Lip Width"},
		{"gene_bs_mouth_lower_lip_width", "Lower Lip Width"},
		{"gene_mouth_lower_lip_def", "Lower Lip Definition"},
		{"gene_bs_mouth_lower_lip_def", "Lower Lip Definition"},
		{"gene_mouth_lower_lip_pads", "Lower Lip Pads"},
		{"gene_mouth_lower_lip_pad", "Lower Lip Pads"},
		{"gene_bs_mouth_lower_lip_pad", "Lower Lip Pads"},
		{"gene_mouth_lip_def", "Lip Definition"},
		{"gene_mouth_philtrum_width", "Philtrum Width"},
		{"gene_bs_mouth_philtrum_width", "Philtrum Width"},
		{"gene_mouth_philtrum_def", "Philtrum Depth"},
		{"gene_bs_mouth_philtrum_def", "Philtrum Depth"},
		{"gene_mouth_philtrum_curve", "Philtrum Curve"},
		{"gene_mouth_philtrum_shape", "Philtrum Shape"},
		{"gene_bs_mouth_philtrum_shape", "Philtrum Shape"},
		{"gene_lip_color", "Lip Colour"},
		{"expressions_mouth", "Mouth Expression"},
	}},
	{id: "jaw", icon: gui.IconJaw, name: "Jaw & Chin", genes: []catalogued{
		{"gene_jaw_width", "Jaw Width"},
		{"gene_jaw_height", "Jaw Height"},
		{"gene_jaw_angle", "Jaw Angle"},
		{"gene_jaw_forward", "Jaw Projection"},
		{"gene_jaw_def", "Jaw Definition"},
		{"gene_bs_jaw_def", "Jaw Definition"},
		{"gene_chin_width", "Chin Width"},
		{"gene_chin_height", "Chin Height"},
		{"gene_chin_forward", "Chin Projection"},
		{"gene_chin_size", "Chin Size"},
		{"gene_chin_length", "Chin Length"},
		{"gene_chin_def", "Chin Definition"},
		{"face_detail_chin_def", "Chin Definition"},
		{"gene_chin_dimple", "Chin Dimple"},
		{"face_detail_chin_cleft", "Chin Cleft"},
	}},
	{id: "ears", icon: gui.IconEars, name: "Ears", genes: []catalogued{
		{"gene_ear_size", "Ear Size"},
		{"gene_bs_ear_size", "Ear Size"},
		{"gene_ear_angle", "Ear Angle"},
		{"gene_bs_ear_angle", "Ear Angle"},
		{"gene_ear_out", "Protrusion"},
		{"gene_bs_ear_outward", "Protrusion"},
		{"gene_ear_upper_bend", "Upper Fold"},
		{"gene_ear_lower_bend", "Lobe Fold"},
		{"gene_bs_ear_bend", "Ear Fold"},
		{"gene_ear_inner_shape", "Inner Shape"},
		{"gene_bs_ear_inner_shape", "Inner Shape"},
	}},
	{id: "body", icon: gui.IconBody, name: "Neck & Body", genes: []catalogued{
		{"gene_neck_length", "Neck Length"},
		{"gene_neck_width", "Neck Width"},
		{"gene_neck_def", "Neck Definition"},
		{"gene_bs_body_type", "Build"},
		{"gene_bs_body_shape", "Muscles"},
		{"gene_bs_bust", "Bust"},
		{"gene_height", "Height"},
		{"poses_height", "Height"},
		{"gene_body_weight", "Weight"},
	}},
	{id: "ageing", icon: gui.IconAgeing, name: "Ageing & Skin", genes: []catalogued{
		{"gene_age", "Apparent Age"},
		{"gene_old_eyes", "Aged Eyes"},
		{"gene_old_forehead", "Aged Forehead"},
		{"gene_old_nose", "Aged Nose"},
		{"gene_old_mouth", "Aged Mouth"},
		{"gene_old_ears", "Aged Ears"},
		{"gene_aging_body", "Aged Body"},
		{"gene_aging_eyes", "Aged Eyes"},
		{"gene_aging_forehead", "Aged Forehead"},
		{"gene_aging_mouth", "Aged Mouth"},
		{"gene_aging_colors", "Ageing Colours"},
		{"gene_crowfeet", "Crow's Feet"},
		{"gene_frown", "Frown Lines"},
		{"gene_surprise", "Forehead Lines"},
		{"expression_brow_wrinkles", "Brow Furrows"},
		{"expression_eye_wrinkles", "Eye Wrinkles"},
		{"expression_forehead_wrinkles", "Forehead Wrinkles"},
		{"expression_other", "Cheek & Nose Wrinkles"},
		{"gene_complexion", "Complexion"},
		// Crusader Kings 3's complexion picks the textures of the skin as
		// well as the colour of the lips, though its ruler designer names it
		// Lip Color after the lips alone.
		{"complexion", "Complexion"},
		{"gene_skin_detail", "Skin Detail"},
		{"gene_skin_noise", "Skin Noise"},
		{"gene_blush", "Blush"},
		{"gene_eye_socket_color", "Eye Socket Colour"},
		{"gene_stubble", "Stubble"},
		{"gene_face_dacals", "Face Marks"},
	}},
	{id: "hair", icon: gui.IconHair, name: "Hair & Beard", genes: []catalogued{
		{"hairstyles", "Hairstyle"},
		{"hair_styles", "Hairstyle"},
		{"beards", "Beard"},
		{"mustaches", "Moustache"},
		{"gene_hair_type", "Hair Type"},
		{"gene_baldness", "Baldness"},
		{"gene_body_hair", "Body Hair"},
	}},
	{id: "props", icon: gui.IconProps, name: "Props", genes: []catalogued{
		{"props", "Prop"},
	}},
	{id: categoryColours, icon: gui.IconColours, name: "Colours", genes: []catalogued{
		{"skin_color", "Skin"},
		{"hair_color", "Hair"},
		{"eye_color", "Eyes"},
	}},
	{id: categoryOther, icon: gui.IconCategory, name: "Other"},
}

// headParts are the genes of the parts of the head: the eyes, the eyelashes
// and the teeth. The games give most of them a single template, or several
// that draw the same part, as Europa Universalis 5's eyes do for its dark and
// light eyes; the head is drawn with whatever they say. The character panel
// lists one only where its templates are a choice, as when a mod adds eyes
// of its own.
var headParts = []string{"eye_accessory", "eye_lashes_accessory", "eyelashes_accessory", "teeth_accessory", "eyes", "mouth_inside"}

// hiddenPart reports whether an accessory gene is a part of the head whose
// templates all draw the same, for every sex, so that there is nothing to
// choose.
func hiddenPart(gene *genes.AccessoryGene) bool {
	if !slices.Contains(headParts, gene.Key) {
		return false
	}

	for _, template := range gene.Templates[min(1, len(gene.Templates)):] {
		for sex := genes.Male; sex <= genes.Girl; sex++ {
			if !slices.Equal(template.For(sex).Choices, gene.Templates[0].For(sex).Choices) {
				return false
			}
		}
	}

	return true
}

// clothing reports whether an accessory gene is one of the clothes the game
// dresses a character in itself, such as headwear or clothes: a gene of the
// same key as one of its special genes. A DNA can give one, as Europa
// Universalis 5's DLC makes ordinary genes of headwear and clothes, but the
// game draws its own and ignores the DNA's, so the panel does not list them
// and the portrait is drawn without them. A DNA saved keeps them as they
// were.
//
// Hair and beards are not clothes, though Crusader Kings 3 makes special
// genes of them: a DNA gives them, the ruler designer saves the ones picked
// in it, and the portrait modifiers of the game only change them.
func clothing(all *genes.Genes, key string) bool {
	gene, ok := all.SpecialAccessoryGenes.Get(key)

	return ok && !bodily(gene)
}

// bodilyGroups are the groups of special accessory genes that are part of a
// character rather than what it wears: Crusader Kings 3's hairstyles and
// beards. Victoria 3 and Europa Universalis 5 make ordinary genes of their
// hair and put no special gene in a group.
var bodilyGroups = []string{"hair", "beard"}

// bodily reports whether an accessory gene is part of a character.
func bodily(gene *genes.AccessoryGene) bool {
	return slices.Contains(bodilyGroups, gene.Group)
}

// dnaAccessoryGenes are the accessory genes a DNA shapes a character with,
// by their keys: the ordinary ones, then the special ones that are part of a
// character, such as Crusader Kings 3's hair, where no ordinary gene has
// their key.
func dnaAccessoryGenes(all *genes.Genes) iter.Seq2[string, *genes.AccessoryGene] {
	return func(yield func(string, *genes.AccessoryGene) bool) {
		for key, gene := range all.AccessoryGenes.All() {
			if !yield(key, gene) {
				return
			}
		}

		for key, gene := range all.SpecialAccessoryGenes.All() {
			if bodily(gene) && !all.AccessoryGenes.Has(key) && !yield(key, gene) {
				return
			}
		}
	}
}

// catalogue finds the category and the name of every gene the catalogue
// knows, by its key.
type catalogue map[string]cataloguePlace

// cataloguePlace is where the catalogue puts a gene.
type cataloguePlace struct {
	category int
	name     string
}

// newCatalogue indexes the categories by the keys of their genes.
func newCatalogue() catalogue {
	index := catalogue{}

	for position, category := range categories {
		for _, gene := range category.genes {
			index[gene.key] = cataloguePlace{category: position, name: gene.name}
		}
	}

	return index
}

// place is the category a gene is listed under and the name it is shown by:
// what the catalogue says, or Other and the gene's own key.
func (c catalogue) place(key string) (int, string) {
	if place, ok := c[key]; ok {
		return place.category, place.name
	}

	return otherCategory(), key
}

// otherCategory is the position of Other among the categories.
func otherCategory() int {
	for position, category := range categories {
		if category.id == categoryOther {
			return position
		}
	}

	return len(categories) - 1
}

// friendly turns a key of the game's files into words to show:
// european_hairstyles becomes European Hairstyles. The games' keys are lower
// case words joined by underscores, which says enough of them to read. The
// templates and accessories of genes are shown by their keys instead, as the
// files that are edited by hand name them.
func friendly(key string) string {
	words := strings.FieldsFunc(key, func(r rune) bool { return r == '_' || r == ' ' })

	for index, word := range words {
		runes := []rune(word)
		runes[0] = unicode.ToUpper(runes[0])
		words[index] = string(runes)
	}

	return strings.Join(words, " ")
}

// dnaGives reports whether an accessory gene is one dnaAccessoryGenes lists.
func dnaGives(all *genes.Genes, key string) bool {
	if all.AccessoryGenes.Has(key) {
		return true
	}

	gene, ok := all.SpecialAccessoryGenes.Get(key)

	return ok && bodily(gene)
}
