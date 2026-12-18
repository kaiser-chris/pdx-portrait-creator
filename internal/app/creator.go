package app

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-asset-go/studio"
	characters "github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/gui"
)

// The character panel lists the genes by category: a rail of the categories
// down its left, each with how many of its genes are changed, and the genes of
// the one picked beside it. A search over every gene takes the place of the
// category while it holds anything. Pointing at a gene, or at a category,
// highlights on the portrait what it changes.

// How the mouse turns and moves the camera: radians per pixel dragged, and
// how much closer one notch of the wheel brings it.
const (
	turnPerPixel = 0.01
	zoomPerNotch = 1.15
)

// The sizes of the panel, unscaled: the width of the rail of categories, the
// tallest a palette is drawn, and the margin of what is drawn over the
// portrait.
const (
	railWidth     = 170
	paletteHeight = 170
	overlayMargin = 12
)

// previewPanel shows the portrait, which the mouse turns: dragged with the
// left button to turn it, with the right or the middle button to move it
// along, the wheel to come closer, a double click to frame it again. Over it are what the portrait started from, its
// sex and age, and the views and the highlight.
func (a *App) previewPanel() {
	defer imgui.End()

	imgui.PushStyleVarVec2(imgui.StyleVarWindowPadding, imgui.Vec2{})
	visible := imgui.Begin(panelPreview)
	imgui.PopStyleVar()

	if !visible {
		return
	}

	switch {
	case a.portrait == nil:
		imgui.TextDisabled("The 3D view could not be started")

		return

	case !a.hasFolders():
		emptyState("No game folder configured", "Add the game's folder in Settings ("+shortcut(",")+")")

		return

	case a.portrait.problem != nil:
		emptyState("The portrait could not be loaded", a.portrait.problem.Error())

		return

	case !a.portrait.loaded():
		emptyState("Loading the portrait...")

		return
	}

	p := a.portrait

	available := imgui.ContentRegionAvail()
	p.width, p.height = int32(max(available.X, 1)), int32(max(available.Y, 1))

	// The portrait is hidden until a starting point has been chosen, on the
	// welcome screen or in the picker, so that what is drawn behind them is
	// not taken for a choice. It is drawn at the panel's size all the same,
	// ready for when it is shown.
	if a.hidden() {
		return
	}

	width, height := p.Viewer.Size()
	origin := imgui.CursorScreenPos()

	// The picture is drawn at the size the panel had last frame, which is
	// what it is shown at too, so that resizing the panel never stretches it.
	a.window.Backend().DrawImageRenderTexture(p.Viewer.Target(), imgui.Vec2{X: float32(width), Y: float32(height)}, true, false)

	// An invisible button over the picture takes the dragging, and lets the
	// controls drawn over it after take the clicks meant for them.
	imgui.SetCursorScreenPos(origin)
	imgui.SetNextItemAllowOverlap()
	imgui.InvisibleButtonV("##turn", imgui.Vec2{X: float32(width), Y: float32(height)},
		imgui.ButtonFlagsMouseButtonLeft|imgui.ButtonFlagsMouseButtonRight|imgui.ButtonFlagsMouseButtonMiddle)

	io := imgui.CurrentIO()
	delta := io.MouseDelta()

	if imgui.IsItemActive() {
		if imgui.IsMouseDragging(imgui.MouseButtonLeft) {
			p.Viewer.Rotate(float64(delta.X)*turnPerPixel, float64(delta.Y)*turnPerPixel)
		}

		// The right or the middle button moves the view along, as in the
		// model viewer: what was under the pointer stays under it.
		if imgui.IsMouseDragging(imgui.MouseButtonRight) || imgui.IsMouseDragging(imgui.MouseButtonMiddle) {
			perPixel := p.Viewer.UnitsPerPixel()
			p.Viewer.Pan(-float64(delta.X)*perPixel, float64(delta.Y)*perPixel)
		}
	}

	if imgui.IsItemHovered() {
		if wheel := io.MouseWheel(); wheel != 0 {
			p.Viewer.Zoom(math.Pow(zoomPerNotch, float64(wheel)))
		}

		if imgui.IsMouseDoubleClicked(imgui.MouseButtonLeft) {
			p.Frame()
		}
	}

	margin := gui.Scaled(overlayMargin)

	imgui.SetCursorScreenPos(imgui.Vec2{X: origin.X + margin, Y: origin.Y + margin})

	if a.state.mode == modeModifiers {
		a.baseBar()
	} else {
		a.portraitBar()
	}

	a.viewBar(origin, imgui.Vec2{X: float32(width), Y: float32(height)}, margin)
	a.stagingBar(origin, imgui.Vec2{X: float32(width), Y: float32(height)}, margin)
}

// portraitBar is drawn over the top of the portrait: what it started from,
// with a way back to it, and its sex and age.
func (a *App) portraitBar() {
	p := a.portrait
	c := p.character

	// The identifier the DNA is saved under, which a character's DNA starts
	// with and an ethnicity or scratch starts without.
	imgui.AlignTextToFramePadding()
	imgui.TextUnformatted(gui.Iconed(gui.IconDNA, "DNA"))
	imgui.SameLine()
	imgui.SetNextItemWidth(gui.Scaled(200))

	alerted := a.identifierAlerted()
	if alerted {
		gui.PushErrorFrame()
	}

	imgui.InputTextWithHint("##identifier", "dna_identifier", &p.basis.identifier, 0, nil)

	if alerted {
		gui.PopErrorFrame()
	}

	imgui.SetItemTooltip(fmt.Sprintf("The key the DNA is saved under (%s). Started from %s.", shortcut("S"), p.basis.describe()))
	imgui.SameLine()

	if imgui.Button(labelResetAll) {
		c.reset(c.Basis)
		p.highlight.forget()
	}

	imgui.SetItemTooltip("Set every gene back to what the portrait started from: " + p.basis.describe())

	imgui.SameLineV(0, gui.Scaled(24))

	for _, sex := range genes.Sexes {
		if toggle(sexLabel(sex), c.Sex == sex) && c.Sex != sex {
			a.start(p.basis, c.DNA(), sex)
		}

		imgui.SameLine()
	}

	imgui.SameLineV(0, gui.Scaled(24))
	imgui.AlignTextToFramePadding()
	imgui.TextUnformatted(gui.Iconed(gui.IconAge, "Age"))
	imgui.SameLine()
	imgui.SetNextItemWidth(gui.Scaled(180))

	if sliderInt("##age", &c.Age, characters.MaxAge, "%d years") {
		c.changed = true
	}

	imgui.SetItemTooltip("The genes' age presets grow a child's features and age a face by it")
}

// viewBar is drawn along the bottom of the portrait: the face and the whole
// figure, and whether pointing at a gene highlights what it changes.
func (a *App) viewBar(origin, size imgui.Vec2, margin float32) {
	p := a.portrait
	style := imgui.CurrentStyle()

	labels := []string{labelFace, labelFigure, labelHighlight}
	width := float32(0)

	for _, label := range labels {
		width += imgui.CalcTextSize(label).X + style.FramePadding().X*2 + style.ItemSpacing().X
	}

	width += a.animationControlsWidth()

	imgui.SetCursorScreenPos(imgui.Vec2{X: origin.X + (size.X-width)/2, Y: origin.Y + size.Y - margin - imgui.FrameHeight()})

	a.viewButtons()

	imgui.SameLine()

	if toggle(labelHighlight, p.highlight.enabled) {
		p.highlight.enabled = !p.highlight.enabled
	}

	imgui.SetItemTooltip("Point at a gene or a category to see what part of the portrait it changes")

	imgui.SameLineV(0, gui.Scaled(gapBeforeAnimation))
	a.animationControls()
}

// toggle is a button drawn in the accent colour while it is on, and reports
// whether it was clicked.
func toggle(label string, on bool) bool {
	if on {
		imgui.PushStyleColorVec4(imgui.ColButton, *imgui.StyleColorVec4(imgui.ColHeaderActive))
	}

	clicked := imgui.Button(label)

	if on {
		imgui.PopStyleColor()
	}

	return clicked
}

// characterPanel lists the genes of the portrait by category, to change.
func (a *App) characterPanel() {
	// A portrait modifier project leaves the DNA of its base as it is.
	if a.state.mode != modeCharacter {
		return
	}

	// Making a character starts with its DNA, so the panel is the tab shown
	// of those it shares once the portrait is, rather than whichever was
	// shown last. A dock node shows the tab of a window that appears in it,
	// as the Portrait Modifiers window does on coming back from a project,
	// so the panel is brought forward for a few frames, until that settles.
	if a.state.selectCharacter > 0 && !a.hidden() {
		a.state.selectCharacter--
		imgui.SetNextWindowFocus()
	}

	defer imgui.End()

	if !imgui.Begin(panelCharacter) {
		return
	}

	if a.portrait == nil || !a.portrait.loaded() {
		imgui.TextDisabled("Nothing loaded yet")

		return
	}

	if a.hidden() {
		imgui.TextDisabled("Pick a starting point first")

		return
	}

	a.geneEditor()
}

// geneEditor is what the character panel shows of a portrait: a search over
// every gene, the rail of the categories, and the genes of the one picked or
// those the search finds. A portrait modifier project shows it too, in a tab
// of its own, to try its portrait modifiers on another DNA.
func (a *App) geneEditor() {
	p := a.portrait
	changed, counts := p.character.Changes()

	// A category the game has no gene of is not listed, so it is not shown
	// either: the first that is takes its place.
	if !p.character.lists(a.state.category) {
		for index := range categories {
			if p.character.lists(index) {
				a.state.category = index

				break
			}
		}
	}

	imgui.SetNextItemWidth(-1)
	imgui.InputTextWithHint("##search", gui.Iconed(gui.IconSearch, fmt.Sprintf("Search all %d genes", p.character.listed())), &a.state.geneSearch, 0, nil)

	// Where the editor is too narrow for the rail beside the genes, as in the
	// DNA tab of a project, the categories are a list above them instead.
	if imgui.ContentRegionAvail().X < gui.Scaled(railWidth*narrowEditor) {
		a.categoryCombo(counts)
	} else {
		if imgui.BeginChildStrV("##categories", imgui.Vec2{X: gui.Scaled(railWidth)}, imgui.ChildFlagsBorders, 0) {
			a.categoryRail(counts)
		}

		imgui.EndChild()
		imgui.SameLine()
	}

	if imgui.BeginChildStrV("##genes", imgui.Vec2{}, imgui.ChildFlagsAlwaysUseWindowPadding, 0) {
		a.geneList(changed)
	}

	imgui.EndChild()
}

// narrowEditor is how many rails wide the gene editor has to be at least to
// show the rail of the categories beside the genes.
const narrowEditor = 2.4

// categoryCombo is the list of the categories to pick one of, in the place
// of the rail where the editor is narrow, each with how many of its genes
// are changed.
func (a *App) categoryCombo(counts map[int]int) {
	p := a.portrait

	label := func(index int) string {
		category := categories[index]
		text := gui.Iconed(category.icon, category.name)

		if count := counts[index]; count > 0 {
			text = fmt.Sprintf("%s (%d)", text, count)
		}

		return text + "###" + category.id
	}

	imgui.SetNextItemWidth(-1)

	if !imgui.BeginComboV("##category", label(a.state.category), imgui.ComboFlagsHeightLarge) {
		return
	}
	defer imgui.EndCombo()

	for index := range categories {
		if !p.character.lists(index) {
			continue
		}

		if imgui.SelectableBoolV(label(index), a.state.category == index, 0, imgui.Vec2{}) {
			a.state.category = index
			a.state.geneSearch = ""
		}
	}
}

// categoryRail lists the categories, each with how many of its genes are
// changed, and highlights what a category changes while it is pointed at.
func (a *App) categoryRail(counts map[int]int) {
	p := a.portrait
	searching := strings.TrimSpace(a.state.geneSearch) != ""

	for index, category := range categories {
		if !p.character.lists(index) {
			continue
		}

		label := gui.Iconed(category.icon, category.name)
		if count := counts[index]; count > 0 {
			label = fmt.Sprintf("%s (%d)", label, count)
		}

		if imgui.SelectableBoolV(label+"###"+category.id, !searching && a.state.category == index, 0, imgui.Vec2{}) {
			a.state.category = index
			a.state.geneSearch = ""
		}

		if imgui.IsItemHovered() {
			if keys := p.character.morphKeys(index); len(keys) > 0 {
				p.highlight.point("category "+category.id, keys)
			}
		}
	}
}

// geneList lists the genes of the category picked, or those the search finds.
func (a *App) geneList(changed map[string]bool) {
	p := a.portrait
	c := p.character

	// What each morph gene does depends on the sex and the age, which may
	// have changed since the list was last drawn.
	c.RefreshIdle()

	search := strings.ToLower(strings.TrimSpace(a.state.geneSearch))

	gui.PushStrongFont()

	if search != "" {
		imgui.TextUnformatted("Search Results")
	} else {
		imgui.TextUnformatted(categories[a.state.category].name)
	}

	gui.PopFont()
	imgui.Separator()

	matches := func(name, key string) bool {
		return search == "" || strings.Contains(strings.ToLower(name), search) || strings.Contains(key, search)
	}

	in := func(category int) bool {
		return search != "" || category == a.state.category
	}

	if search == "" && categories[a.state.category].id == characters.CategoryColours {
		a.colourList(changed)

		return
	}

	shown := 0

	for _, index := range c.morphOrder() {
		morph := &c.Morphs[index]
		if !in(morph.Category) || !matches(morph.Name, morph.Gene.Key) {
			continue
		}

		a.morphRow(morph, changed[morph.Gene.Key], search != "")
		shown++
	}

	for index := range c.Accessories {
		accessory := &c.Accessories[index]
		if accessory.Hidden || !in(accessory.Category) || !matches(accessory.Name, accessory.Gene.Key) {
			continue
		}

		a.accessoryRow(accessory, changed[accessory.Gene.Key], search != "")
		shown++
	}

	switch {
	case shown == 0 && search != "":
		imgui.TextDisabled("No gene is called that")
	case search == "" && categories[a.state.category].id == characters.CategoryOther:
		imgui.Spacing()
		dimmedWrapped("Genes the creator has no name for, such as those of a mod, are listed here under their own key.")
	}
}

// geneHeading is the name of a gene, dimmed for one that draws nothing,
// which idle says the reason of, with the category it is in while searching,
// and its key to the right.
func geneHeading(name, key, idle string, category int, searching bool) {
	if idle == "" {
		imgui.TextUnformatted(name)
	} else {
		imgui.TextDisabled(name)
		imgui.SetItemTooltip(idle)
	}

	if searching {
		imgui.SameLine()
		imgui.TextDisabled("in " + categories[category].name)
	}

	if name == key {
		return
	}

	// The key is shown to the right where it fits beside the name, and on a
	// line of its own below it where it does not.
	width := imgui.CalcTextSize(key).X
	imgui.SameLine()

	if room := imgui.ContentRegionAvail().X; room >= width {
		imgui.SetCursorPosX(imgui.CursorPosX() + room - width)
	} else {
		imgui.NewLine()
	}

	imgui.TextDisabled(key)
}

// resetButton is a small button that sets a gene back to what the portrait
// started from, drawn only for a gene that is changed, and reports whether it
// was clicked. An unchanged gene keeps its place empty, so that the sliders
// line up.
func resetButton(changed bool) bool {
	width := imgui.CalcTextSize(resetLabel).X + imgui.CurrentStyle().FramePadding().X*2

	imgui.SameLine()

	if !changed {
		imgui.Dummy(imgui.Vec2{X: width, Y: imgui.FrameHeight()})

		return false
	}

	clicked := imgui.ButtonV(resetLabel, imgui.Vec2{X: width})
	imgui.SetItemTooltip("Set the gene back to what the portrait started from")

	return clicked
}

// resetLabel is the label of the buttons that set a gene back.
var resetLabel = gui.Iconed(gui.IconReset, "Reset")

// sliderWidth is the width a slider takes beside a reset button.
func sliderWidth() float32 {
	style := imgui.CurrentStyle()

	return imgui.ContentRegionAvail().X - imgui.CalcTextSize(resetLabel).X - style.FramePadding().X*2 - style.ItemSpacing().X
}

// morphRow is one morph gene: its name, a choice of its templates where it
// has more than one, and its strength, shown from -100 to 100 around the
// middle a neutral DNA leaves it at.
func (a *App) morphRow(morph *characters.Morph, changed, searching bool) {
	p := a.portrait
	c := p.character

	imgui.PushIDStr(morph.Gene.Key)
	imgui.BeginGroup()

	geneHeading(morph.Name, morph.Gene.Key, morph.Idle, morph.Category, searching)

	if len(morph.Gene.Templates) > 1 {
		names := make([]string, len(morph.Gene.Templates))
		for position, template := range morph.Gene.Templates {
			names[position] = template.Name
		}

		if picked, ok := a.templateCombo(names, morph.Template); ok {
			morph.Template = picked
			c.changed = true
		}
	}

	imgui.SetNextItemWidth(sliderWidth())

	if sliderInt("##value", &morph.Value, characters.MaxValue, signed(morph.Value)) {
		c.changed = true
	}

	// While the slider is dragged the portrait is shown plain, so that the
	// change can be seen rather than the highlight over it.
	if imgui.IsItemActive() {
		p.highlight.hold()
	}

	if resetButton(changed) {
		c.resetGene(morph.Gene.Key)
	}

	imgui.EndGroup()

	if imgui.IsItemHoveredV(imgui.HoveredFlagsAllowWhenBlockedByActiveItem) {
		p.highlight.point(morph.Gene.Key, []string{morph.Gene.Key})
	}

	rowGap()
	imgui.PopID()
}

// templateCombo is the list of a gene's templates to pick one of, by the
// names the game's files give them, with a search above it: a gene such as
// the hairstyles has dozens. It reports the position of the template picked,
// when another is.
func (a *App) templateCombo(names []string, current int) (int, bool) {
	imgui.SetNextItemWidth(-1)

	return a.searchList("##template", names[current], names, nil, current)
}

// searchList is a list to pick one of its entries from, with a search above
// it, for the lists that run long: a gene's templates, and the game's
// environments, cameras and animations. labels are what the search looks in
// and shows what it finds by, and shown, where given, what the list shows
// while nothing is searched for, such as the animations' variants indented
// under their sets. It reports the position of the entry picked, when another
// is.
//
// Only one list is open at a time, so they share the one search, which is
// emptied and takes the keyboard each time a list opens.
func (a *App) searchList(id, preview string, labels, shown []string, current int) (int, bool) {
	// The list opens as wide as its longest label, which a set and its
	// variant make long, and never narrower than itself. The label of the
	// most bytes is taken for the widest, which measures one of hundreds.
	longest := ""
	for _, label := range labels {
		if len(label) > len(longest) {
			longest = label
		}
	}

	style := imgui.CurrentStyle()
	width := imgui.CalcTextSize(longest).X + style.WindowPadding().X*2 + style.ScrollbarSize() + style.ItemSpacing().X
	imgui.SetNextWindowSizeConstraints(imgui.Vec2{X: max(width, imgui.CalcItemWidth())}, imgui.Vec2{X: math.MaxFloat32, Y: math.MaxFloat32})

	open := imgui.BeginComboV(id, preview, imgui.ComboFlagsHeightLarge)

	// An open list has begun its popup, which is the last item then.
	if a.listed != nil && !open {
		a.listed(id, imgui.ItemRectMin(), imgui.ItemRectMax())
	}

	if !open {
		return 0, false
	}
	defer imgui.EndCombo()

	if imgui.IsWindowAppearing() {
		a.state.listSearch = ""
		imgui.SetKeyboardFocusHere()
	}

	imgui.SetNextItemWidth(-1)
	entered := imgui.InputTextWithHint("##search", gui.Iconed(gui.IconSearch, "Search"), &a.state.listSearch, imgui.InputTextFlagsEnterReturnsTrue, nil)

	// A gap of the list's own background sets the search apart from what
	// it finds.
	imgui.Spacing()

	found := matching(labels, a.state.listSearch)

	// Enter takes the first entry found.
	if entered && len(found) > 0 {
		imgui.CloseCurrentPopup()

		return found[0], found[0] != current
	}

	if len(found) == 0 {
		imgui.TextDisabled("Nothing matches")

		return 0, false
	}

	if shown == nil || strings.TrimSpace(a.state.listSearch) != "" {
		shown = labels
	}

	// The entries scroll beneath the search, which stays where it is.
	appearing := imgui.IsWindowAppearing()
	rows := min(len(found), listRows)

	imgui.BeginChildStrV("##entries", imgui.Vec2{Y: float32(rows) * imgui.TextLineHeightWithSpacing()}, 0, 0)
	defer imgui.EndChild()

	picked, ok := 0, false

	for _, position := range found {
		// The label keeps an entry's id when what is shown of it changes.
		if imgui.SelectableBoolV(shown[position]+"###"+labels[position], position == current, 0, imgui.Vec2{}) && position != current {
			picked, ok = position, true
			imgui.CloseCurrentPopup()
		}

		if position == current && appearing {
			imgui.SetScrollHereY()
		}
	}

	return picked, ok
}

// listRows is how many entries a list with a search shows before it
// scrolls.
const listRows = 16

// matching are the positions of the names that hold a search, whatever their
// case, in order; all of them for an empty search.
func matching(names []string, search string) []int {
	search = strings.ToLower(strings.TrimSpace(search))

	var found []int

	for position, name := range names {
		if search == "" || strings.Contains(strings.ToLower(name), search) {
			found = append(found, position)
		}
	}

	return found
}

// sliderInt is Dear ImGui's slider from 0 to high, clamped, for a value
// pdx-parser-go keeps as an int, where Dear ImGui edits an int32.
func sliderInt(label string, value *int, high int32, format string) bool {
	edited := int32(*value)
	if !imgui.SliderIntV(label, &edited, 0, high, format, imgui.SliderFlagsAlwaysClamp) {
		return false
	}

	*value = int(edited)

	return true
}

// place32 is a place in a palette as Dear ImGui edits it, and placeOf the
// place again as pdx-parser-go keeps it.
func place32(place [2]int) [2]int32 {
	return [2]int32{int32(place[0]), int32(place[1])}
}

func placeOf(place [2]int32) [2]int {
	return [2]int{int(place[0]), int(place[1])}
}

// signed shows a gene's strength from -100 to 100 around the middle of its
// values, as the slider's label. It holds no verb of a format, so the slider
// shows it as it is.
func signed(value int) string {
	shown := int(math.Round((float64(value) - characters.MaxValue/2.0) / (characters.MaxValue / 2.0) * 100))
	if shown == 0 {
		return "0"
	}

	return fmt.Sprintf("%+d", shown)
}

// accessoryRow is one accessory gene: its template, and the strength that
// picks one of the template's accessories, shown as the accessory picked.
func (a *App) accessoryRow(accessory *characters.Accessory, changed, searching bool) {
	c := a.portrait.character

	imgui.PushIDStr(accessory.Gene.Key)
	imgui.BeginGroup()

	geneHeading(accessory.Name, accessory.Gene.Key, "", accessory.Category, searching)

	names := make([]string, len(accessory.Templates))
	for position, template := range accessory.Templates {
		names[position] = template.Name
	}

	if picked, ok := a.templateCombo(names, accessory.Template); ok {
		accessory.Template, accessory.Absent = picked, false
		c.partsChanged = true
	}

	label := "Nothing"
	if picked, ok := c.Picked(accessory); ok && picked != characters.EmptyAccessory {
		label = picked
	}

	imgui.SetNextItemWidth(sliderWidth())

	if sliderInt("##value", &accessory.Value, characters.MaxValue, strings.ReplaceAll(label, "%", "%%")) {
		accessory.Absent = false
		c.partsChanged = true
	}

	imgui.SetItemTooltip("Picks one of the template's accessories by their weights")

	if resetButton(changed) {
		c.resetGene(accessory.Gene.Key)
	}

	imgui.EndGroup()
	rowGap()
	imgui.PopID()
}

// colourList shows the palettes of the colour genes, each a picture to pick
// the colour from, with where the ethnicity the portrait started from picks
// its colours outlined.
func (a *App) colourList(changed map[string]bool) {
	p := a.portrait
	c := p.character

	// The boxes the ethnicity picks its colours from can be hidden, to see
	// the palettes plain.
	if p.basis.ethnicity != nil {
		imgui.Checkbox("Show ethnicity ranges", &a.state.ethnicityBoxes)
		imgui.SetItemTooltip("Outline the boxes of the palettes the ethnicity " + p.basis.key + " picks the colours of its characters from, each by its weight")
		rowGap()
	}

	for _, what := range []string{"skin", "hair", "eye"} {
		colour, ok := c.Colour(what)
		if !ok {
			continue
		}

		imgui.PushIDStr(colour.Gene.Key)

		geneHeading(colour.Name, colour.Gene.Key, "", colour.Category, false)

		swatch := p.swatches[what]
		if swatch == nil {
			imgui.TextDisabled("Its palette could not be read")
			imgui.PopID()

			continue
		}

		picking := place32(colour.Value)

		left, width, picked := a.palettePicker(colour.Gene, &picking, swatch)
		if picked {
			colour.Value = placeOf(picking)
			c.coloursChanged = true
		}

		// Where in the palette the colour is, to type in, as wide as the
		// palette and beneath it, and the way back to the basis's beside it.
		imgui.SetCursorPosX(left)
		imgui.SetNextItemWidth(width)

		place := place32(colour.Value)
		if imgui.InputInt2("##place", &place) {
			for axis := range place {
				place[axis] = min(max(place[axis], 0), characters.MaxValue)
			}

			if placeOf(place) != colour.Value {
				colour.Value = placeOf(place)
				c.coloursChanged = true
			}
		}

		imgui.SetItemTooltip("Where the colour is in the palette, across and down, from 0 to 255")

		if changed[colour.Gene.Key] {
			imgui.SameLine()

			if imgui.Button(resetLabel) {
				c.resetGene(colour.Gene.Key)
			}

			imgui.SetItemTooltip("Set the colour back to what the portrait started from")
		}

		rowGap()
		imgui.PopID()
	}
}

// palettePicker draws a palette to pick a colour gene's place in by clicking
// or dragging, with the place marked and the rectangles of the ethnicity
// outlined. A palette held to paletteHeight is narrower than the panel, and
// stands in the middle of it; it returns where the palette's left edge is,
// as a cursor position, and its width, for what is drawn beneath it, and
// whether the place was picked anew. The place is the gene's two numbers
// from 0 to 255, of a DNA or of a portrait modifier's colour change.
func (a *App) palettePicker(gene *genes.ColorGene, value *[2]int32, swatch *image.RGBA) (left, width float32, changed bool) {
	p := a.portrait

	bounds := swatch.Bounds()
	available := imgui.ContentRegionAvail().X
	width = available
	height := width * float32(bounds.Dy()) / float32(bounds.Dx())

	if limit := gui.Scaled(paletteHeight); height > limit {
		width, height = limit*float32(bounds.Dx())/float32(bounds.Dy()), limit
	}

	left = imgui.CursorPosX() + (available-width)/2
	imgui.SetCursorPosX(left)

	size := imgui.Vec2{X: width, Y: height}
	origin := imgui.CursorScreenPos()

	// A game that looks its hair colour up from the other side of the
	// palette has the palette shown the same way round, so that where the
	// place is marked is the colour the hair is; see pdx-asset-go's
	// Grading.HairColour.
	from, to := imgui.Vec2{}, imgui.Vec2{X: 1, Y: 1}
	if gene.Color == "hair" && p.Staging.Grading.MirroredHair {
		from.X, to.X = 1, 0
	}

	imgui.ImageV(a.swatchTexture(swatch), size, from, to)
	imgui.SetCursorScreenPos(origin)
	imgui.InvisibleButtonV("##palette", size, imgui.ButtonFlagsMouseButtonLeft)

	if imgui.IsItemActive() {
		mouse := imgui.MousePos()
		u := min(max((mouse.X-origin.X)/width, 0), 1)
		v := min(max((mouse.Y-origin.Y)/height, 0), 1)

		next := [2]int32{int32(math.Round(float64(u) * characters.MaxValue)), int32(math.Round(float64(v) * characters.MaxValue))}
		if next != *value {
			*value, changed = next, true
		}
	}

	draw := imgui.WindowDrawList()
	at := func(u, v float64) imgui.Vec2 {
		return imgui.Vec2{X: origin.X + float32(u)*width, Y: origin.Y + float32(v)*height}
	}

	// The ethnicity picks its colours from these rectangles, each by its
	// weight, which pointing at one says, while they are shown.
	var boxes []genes.ColorChoice
	if p.basis.ethnicity != nil && a.state.ethnicityBoxes {
		if colours, ok := p.basis.ethnicity.Color(gene.Key); ok {
			boxes = colours.Choices
		}
	}

	outline := imgui.ColorConvertFloat4ToU32(imgui.Vec4{X: 1, Y: 1, Z: 1, W: 0.55})
	for _, choice := range boxes {
		draw.AddRectV(at(choice.From[0], choice.From[1]), at(choice.To[0], choice.To[1]), outline, 0, gui.Scaled(1), 0)
	}

	if imgui.IsItemHovered() {
		mouse := imgui.MousePos()
		tip := paletteTooltip(p.basis.key, boxes, float64((mouse.X-origin.X)/width), float64((mouse.Y-origin.Y)/height))

		// Dear ImGui reads a tooltip as a format, in which a percent sign
		// starts a verb, so the percentages are written doubled.
		imgui.SetTooltip(strings.ReplaceAll(tip, "%", "%%"))
	}

	marker := at(float64(value[0])/characters.MaxValue, float64(value[1])/characters.MaxValue)
	draw.AddCircleV(marker, gui.Scaled(6), imgui.ColorConvertFloat4ToU32(imgui.Vec4{W: 1}), 0, gui.Scaled(3))
	draw.AddCircleV(marker, gui.Scaled(6), imgui.ColorConvertFloat4ToU32(imgui.Vec4{X: 1, Y: 1, Z: 1, W: 1}), 0, gui.Scaled(1.5))

	return left, width, changed
}

// paletteTooltip is what pointing at a palette says: how to pick a colour,
// and, at a place inside the boxes the ethnicity outlines, how often the
// ethnicity picks its colour from each box there.
func paletteTooltip(ethnicity string, boxes []genes.ColorChoice, u, v float64) string {
	lines := []string{"Click or drag to pick the colour"}

	total := 0
	for _, box := range boxes {
		total += max(box.Weight, 0)
	}

	for _, box := range boxes {
		low := [2]float64{min(box.From[0], box.To[0]), min(box.From[1], box.To[1])}
		high := [2]float64{max(box.From[0], box.To[0]), max(box.From[1], box.To[1])}

		if u < low[0] || u > high[0] || v < low[1] || v > high[1] || total == 0 {
			continue
		}

		lines = append(lines, fmt.Sprintf("The ethnicity %s picks its colour from this box %.0f%% of the time", ethnicity, float64(max(box.Weight, 0))*100/float64(total)))
	}

	if len(lines) == 1 && len(boxes) > 0 {
		lines = append(lines, fmt.Sprintf("The boxes are where the ethnicity %s picks its colour from", ethnicity))
	}

	return strings.Join(lines, "\n")
}

// swatchTexture is a palette uploaded for the interface to draw, uploaded the
// first time it is drawn. The palettes of a load that was replaced are
// released.
func (a *App) swatchTexture(swatch *image.RGBA) imgui.TextureRef {
	if reference, ok := a.swatchTextures[swatch]; ok {
		return reference
	}

	for kept, reference := range a.swatchTextures {
		current := false

		for _, shown := range a.portrait.swatches {
			current = current || shown == kept
		}

		if !current {
			a.window.Backend().DeleteTexture(reference)
			delete(a.swatchTextures, kept)
		}
	}

	if a.swatchTextures == nil {
		a.swatchTextures = map[*image.RGBA]imgui.TextureRef{}
	}

	bounds := swatch.Bounds()
	reference := a.window.Backend().CreateTextureRgba(swatch, bounds.Dx(), bounds.Dy())
	a.swatchTextures[swatch] = reference

	return reference
}

// emptyState draws dimmed lines in the middle of a panel, saying why it has
// nothing in it.
func emptyState(lines ...string) {
	available := imgui.ContentRegionAvail()
	lineHeight := imgui.TextLineHeightWithSpacing()

	imgui.Dummy(imgui.Vec2{Y: max((available.Y-lineHeight*float32(len(lines)))/2, 0)})

	for _, line := range lines {
		width := imgui.CalcTextSize(line).X
		imgui.SetCursorPosX(imgui.CursorPosX() + max((available.X-width)/2, 0))
		imgui.TextDisabled(line)
	}
}

// rowGap is the space between one gene and the next, more than between the
// lines of one, so that each reads as a group.
func rowGap() {
	imgui.Dummy(gui.ScaledVec2(0, 10))
}

// hidden reports whether the portrait and its genes are hidden, which they
// are until a starting point has been chosen: while the welcome screen or
// the picker is open.
func (a *App) hidden() bool {
	return a.state.welcome || a.state.picker.open
}

// viewButtons switch the camera between the face and the whole figure, which
// is kept for the portraits drawn after.
func (a *App) viewButtons() {
	p := a.portrait

	free := p.Staging.Camera == ""

	// Framing the face or the figure lets go of the camera picked.
	if toggle(labelFace, free && !p.Figure) {
		p.Figure, p.Staging.Camera = false, ""
		p.Frame()
	}

	imgui.SameLine()

	if toggle(labelFigure, free && p.Figure) {
		p.Figure, p.Staging.Camera = true, ""
		p.Frame()
	}
}

// sexLabel is what a sex is picked by: its icon and its name. The game knows
// four, a man, a woman, a boy and a girl, whose genes can be set apart.
func sexLabel(sex genes.Sex) string {
	icons := map[genes.Sex]string{genes.Male: gui.IconMale, genes.Female: gui.IconFemale, genes.Boy: gui.IconBoy, genes.Girl: gui.IconGirl}

	return gui.Iconed(icons[sex], characters.Friendly(sex.String()))
}

// The labels of the buttons over the portrait and in the picker, with their
// icons.
var (
	labelFace      = gui.Iconed(gui.IconFace, "Face")
	labelFigure    = gui.Iconed(gui.IconBody, "Whole Figure")
	labelHighlight = gui.Iconed(gui.IconHighlight, "Highlight Areas")
	labelResetAll  = gui.Iconed(gui.IconReset, "Reset All")
)

// The animation controls beside the views: how far apart from them they
// stand, and how wide the list of animations is, unscaled.
const (
	gapBeforeAnimation = 24
	animationListWidth = 260
)

// noAnimation is what the list of animations calls playing none.
const noAnimation = "none"

// animationControlsWidth is how wide the animation controls are, for the bar
// to be centred with them.
func (a *App) animationControlsWidth() float32 {
	style := imgui.CurrentStyle()

	return gui.Scaled(gapBeforeAnimation) + imgui.CalcTextSize(gui.IconAnimation).X + style.ItemSpacing().X +
		gui.Scaled(animationListWidth) + style.ItemSpacing().X + imgui.FrameHeight() + style.FramePadding().X*2
}

// animationControls pick the animation the portrait plays, among the sets of
// the folders and their variants for its sex, and stop and start its clock.
func (a *App) animationControls() {
	p := a.portrait
	playing := &p.Animation

	imgui.AlignTextToFramePadding()
	imgui.TextUnformatted(gui.IconAnimation)
	imgui.SetItemTooltip("The animation the portrait plays")
	imgui.SameLine()

	current := noAnimation
	if !playing.None {
		current = studio.Choice{Set: playing.Set, Variant: playing.Variant}.Label()
	}

	imgui.SetNextItemWidth(gui.Scaled(animationListWidth))

	// None comes first, then every set with its variants indented under it,
	// which a search shows by their whole labels, set and variant.
	choices := playing.Choices(p.Sex)
	labels, shown := []string{noAnimation}, []string{noAnimation}
	at := 0

	for position, choice := range choices {
		labels = append(labels, choice.Label())

		if choice.Variant == "" {
			shown = append(shown, choice.Label())
		} else {
			shown = append(shown, "    "+choice.Variant)
		}

		if !playing.None && choice.Set == playing.Set && choice.Variant == playing.Variant {
			at = position + 1
		}
	}

	if picked, ok := a.searchList("##animation", current, labels, shown, at); ok {
		if picked == 0 {
			playing.None = true
		} else {
			choice := choices[picked-1]
			playing.None, playing.Set, playing.Variant = false, choice.Set, choice.Variant
		}

		playing.Restart(p.Sex)
	}

	imgui.SameLine()

	icon, tip := gui.IconPause, "Pause the animation"
	if playing.Paused {
		icon, tip = gui.IconPlay, "Play the animation"
	}

	imgui.BeginDisabledV(playing.None)

	if imgui.Button(icon) {
		playing.Paused = !playing.Paused
	}

	imgui.EndDisabled()
	imgui.SetItemTooltip(tip)
}

// The staging bar over the view bar: how wide each of its lists is, unscaled.
const stagingListWidth = 280

// What the staging lists call the renderer's own lights and a camera framed
// freely.
const (
	noEnvironment = "studio"
	noCamera      = "free"
)

// stagingBar picks the environment that lights the portrait and the camera
// that looks at it, among the game's own, over the views along the bottom.
func (a *App) stagingBar(origin, size imgui.Vec2, margin float32) {
	p := a.portrait
	style := imgui.CurrentStyle()

	listWidth := gui.Scaled(stagingListWidth)
	iconWidth := imgui.CalcTextSize(gui.IconLight).X + style.ItemSpacing().X
	width := 2*(iconWidth+listWidth) + gui.Scaled(gapBeforeAnimation)

	imgui.SetCursorScreenPos(imgui.Vec2{
		X: origin.X + (size.X-width)/2,
		Y: origin.Y + size.Y - margin - imgui.FrameHeight()*2 - style.ItemSpacing().Y,
	})

	imgui.AlignTextToFramePadding()
	imgui.TextUnformatted(gui.IconLight)
	imgui.SetItemTooltip("The environment of gfx/portraits/environments that lights the portrait")
	imgui.SameLine()
	imgui.SetNextItemWidth(listWidth)

	if picked, ok := a.searchCombo("##environment", p.Staging.Environment, noEnvironment, p.Staging.EnvironmentKeys()); ok {
		p.Staging.PickEnvironment(picked)
	}

	imgui.SameLineV(0, gui.Scaled(gapBeforeAnimation))
	imgui.AlignTextToFramePadding()
	imgui.TextUnformatted(gui.IconCamera)
	imgui.SetItemTooltip("The camera of gfx/portraits/cameras that looks at the portrait")
	imgui.SameLine()
	imgui.SetNextItemWidth(listWidth)

	if picked, ok := a.searchCombo("##camera", p.Staging.Camera, noCamera, p.Staging.CameraKeys()); ok {
		p.Staging.Camera = picked
		p.Frame()
	}
}
