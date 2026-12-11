package app

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/gui"
)

// The workspace of a portrait modifier project has windows of its own in the
// place of the character panel: on the left the Modifiers window, which lists
// the groups and the elements of the one picked, with the Worn With tab, which
// picks what the base wears of the other groups, and the DNA tab, which
// changes the base to try them on; the Element window on the right, which
// edits the element picked; and the Weight window, which shows when the game
// uses it. The portrait in the middle wears the element picked, on a base the
// bar over it swaps for another.

// workflow is what the windows are for.
type workflow int

const (
	modeCharacter workflow = iota
	modeModifiers
)

// workspaceState is what the windows of a project remember between frames.
type workspaceState struct {
	groupSearch, elementSearch string

	// listSearch is the search of the list open in the Element window, which
	// they share, as only one is open at a time.
	listSearch string

	showWeight bool

	// The dialogs of the project and their forms; see projectdialogs.go and
	// modsave.go.
	newElement newElementForm
	newGroup   newGroupForm
	save       saveForm
}

// setMode changes the workflow the windows are for. The character being
// made keeps its looks through a project, which dresses its base its own
// way.
func (a *App) setMode(mode workflow) {
	if a.state.mode == mode {
		return
	}

	if p := a.portrait; p != nil && p.character != nil {
		groups := p.character.looks.groups

		if mode == modeModifiers {
			a.state.characterLooks = p.character.looks
			p.character.looks = looks{groups: groups}
		} else {
			kept := a.state.characterLooks
			kept.groups = groups
			p.character.looks = kept
		}

		p.character.redress()
	}

	// A project shows the whole figure, the clothes it is mostly about from
	// head to toe, or the upper body Europa Universalis 5's portraits have,
	// rather than the face a character is made by; the character's view is
	// kept for coming back to it.
	if p := a.portrait; p != nil {
		if mode == modeModifiers {
			a.state.characterView = portraitView{figure: p.figure, camera: p.staging.camera}
			p.figure, p.staging.camera = true, ""
		} else {
			p.figure, p.staging.camera = a.state.characterView.figure, a.state.characterView.camera
		}

		p.framing = true
	}

	a.state.mode = mode
	if mode == modeCharacter {
		a.state.selectCharacter = selectFrames
	} else {
		a.state.selectProject = selectFrames
	}
}

// syncLooks gives the looks the groups as the project draws them, and in a
// project dresses the base in the element picked, with what the Worn With tab
// picks of the other groups.
func (a *App) syncLooks() {
	p := a.portrait
	if p == nil || p.character == nil {
		return
	}

	l := &p.character.looks
	l.groups = a.project.over(p.modifiers)

	if a.state.mode != modeModifiers {
		return
	}

	pr := a.project

	if !l.on || l.editingGroup != pr.group || l.editing != pr.element {
		l.on = true
		l.editingGroup, l.editing = pr.group, pr.element
		p.character.redress()
	}
}

// baseBar is drawn over the top of the portrait of a project: the base that
// wears the portrait modifiers, with a way to another, and its sex and age.
func (a *App) baseBar() {
	p := a.portrait
	c := p.character

	imgui.AlignTextToFramePadding()
	imgui.TextUnformatted("Base")
	imgui.SameLine()

	if imgui.Button(gui.Iconed(gui.IconPerson, p.basis.describe())) {
		a.startOver()
	}

	imgui.SetItemTooltip("Wear the portrait modifiers on another character; what the project has changed stays as it is")

	imgui.SameLineV(0, gui.Scaled(24))

	for _, sex := range genes.Sexes {
		if toggle(sexLabel(sex), c.sex == sex) && c.sex != sex {
			a.start(p.basis, c.dna(), sex)
		}

		imgui.SameLine()
	}

	// The portrait of a project shares the window with two others, so the
	// age and what the base wears go on a line of their own.
	imgui.NewLine()
	imgui.SetCursorPosX(gui.Scaled(overlayMargin))
	imgui.AlignTextToFramePadding()
	imgui.TextUnformatted(gui.Iconed(gui.IconAge, "Age"))
	imgui.SameLine()
	imgui.SetNextItemWidth(gui.Scaled(140))

	if imgui.SliderIntV("##age", &c.age, 0, maxAge, "%d years", imgui.SliderFlagsAlwaysClamp) {
		c.changed = true
	}
}

// projectPanel is the Modifiers window of a project: the groups, and
// the elements of the one picked.
func (a *App) projectPanel() {
	if a.state.mode != modeModifiers {
		return
	}

	a.dockFirstTime(panelProject, panelPreview, imgui.DirLeft, projectListRatio)

	// The portrait modifiers are what a project is about, so their window is
	// the tab shown of those it shares, the Worn With and the DNA tabs beside
	// it; see selectCharacter.
	if a.state.selectProject > 0 && !a.hidden() {
		a.state.selectProject--
		imgui.SetNextWindowFocus()
	}

	defer imgui.End()

	if !imgui.Begin(panelProject) {
		return
	}

	if a.portrait == nil || !a.portrait.loaded() || a.hidden() {
		imgui.TextDisabled("Pick a base first")

		return
	}

	pr := a.project
	ws := &a.state.workspace
	groups := a.portrait.character.looks.groups

	imgui.SetNextItemWidth(-1)
	imgui.InputTextWithHint("##groups", gui.Iconed(gui.IconSearch, fmt.Sprintf("Filter %d portrait modifiers", len(groups))), &ws.groupSearch, 0, nil)

	if imgui.BeginChildStrV("##grouplist", imgui.Vec2{Y: imgui.ContentRegionAvail().Y * groupListShare}, imgui.ChildFlagsBorders, 0) {
		search := strings.ToLower(strings.TrimSpace(ws.groupSearch))

		for _, group := range groups {
			if search != "" && !strings.Contains(strings.ToLower(group.Key), search) {
				continue
			}

			detail := fmt.Sprintf("%d", len(group.Modifiers))
			if changed, ok := pr.groups[group.Key]; ok && changed.unsaved() {
				detail = fmt.Sprintf("%s · %d", unsavedSummary(changed), len(group.Modifiers))
			}

			if listRow(group.Key, detail, group.Key == pr.group, group.Usage != usageGame) && group.Key != pr.group {
				pr.group, pr.element, ws.elementSearch = group.Key, "", ""
			}

			if group.Usage != usageGame {
				imgui.SetItemTooltip("usage = " + group.Usage + ": only worn where script names it")
			}
		}
	}

	imgui.EndChild()

	if imgui.Button(gui.Iconed(gui.IconAdd, "New portrait modifier...")) {
		a.openNewGroup()
	}

	imgui.Separator()

	group, ok := a.portrait.character.looks.group(pr.group)
	if !ok {
		imgui.TextDisabled("Pick a portrait modifier to see its elements")

		return
	}

	gui.PushStrongFont()
	imgui.TextUnformatted("Elements of " + group.Key)
	gui.PopFont()

	if imgui.Button(gui.Iconed(gui.IconAdd, "New element...")) {
		a.openNewElement(group.Key, nil)
	}

	names := make([]string, len(group.Modifiers))
	for index := range group.Modifiers {
		names[index] = group.Modifiers[index].Name
	}

	shown := matching(names, ws.elementSearch)

	imgui.SetNextItemWidth(-1)
	imgui.InputTextWithHint("##elements", gui.Iconed(gui.IconSearch, fmt.Sprintf("Search %d elements", len(names))), &ws.elementSearch, 0, nil)

	if strings.TrimSpace(ws.elementSearch) != "" {
		imgui.TextDisabled(fmt.Sprintf("%d of %d", len(shown), len(names)))
	}

	if imgui.BeginChildStrV("##elementlist", imgui.Vec2{}, imgui.ChildFlagsBorders, 0) {
		changed := pr.groups[group.Key]

		for _, position := range shown {
			name := names[position]

			detail := ""
			if changed != nil {
				detail = stateLabel(changed.elements[name])
			}

			imgui.PushIDInt(int32(position))

			if listRow(name, detail, name == pr.element, false) {
				pr.element = name
			}

			imgui.PopID()
		}
	}

	imgui.EndChild()
}

// baseDNAPanel is the DNA tab of a project, beside the Modifiers window:
// the genes of the base, to change to try the portrait modifiers on another
// face or body. What is changed there is never saved; the project
// saves its portrait modifiers alone.
func (a *App) baseDNAPanel() {
	if a.state.mode != modeModifiers || !a.dockFirstTime(panelBaseDNA, panelProject, imgui.DirNone, 0) {
		return
	}

	defer imgui.End()

	if !imgui.Begin(panelBaseDNA) {
		return
	}

	if a.portrait == nil || !a.portrait.loaded() || a.hidden() {
		imgui.TextDisabled("Pick a base first")

		return
	}

	gui.WarningText(gui.Iconed(gui.IconWarning, "Changes here are not saved"))
	dimmedWrapped("The DNA of the base, to try the portrait modifiers on another face or body. Start a character from File > New Portrait to make one to keep.")
	imgui.Separator()

	a.geneEditor()
}

// wearPanel is the Worn With tab of a project, beside the Modifiers window:
// what the base wears of the groups other than the one edited, to see the
// element edited together with them, picked as in the Portrait Modifiers
// window of a character.
func (a *App) wearPanel() {
	if a.state.mode != modeModifiers || !a.dockFirstTime(panelWear, panelProject, imgui.DirNone, 0) {
		return
	}

	defer imgui.End()

	if !imgui.Begin(panelWear) {
		return
	}

	if a.portrait == nil || !a.portrait.loaded() || a.hidden() {
		imgui.TextDisabled("Pick a base first")

		return
	}

	pr := a.project
	l := &a.portrait.character.looks

	dimmedWrapped("What the base wears of the other portrait modifiers with the element edited, to see them together. Pointing at an element in a list tries it on.")
	imgui.Separator()

	var shown []*genes.ModifierGroup

	for _, group := range l.groups {
		if group.Usage == usageGame && group.Key != pr.group {
			shown = append(shown, group)
		}
	}

	a.looksTable(shown, 0)
}

// The workspace's proportions: how much of the portrait's node the list of
// groups takes when it is first docked, and how much of its window the list
// of groups takes above the elements.
const (
	projectListRatio = 0.27
	groupListShare   = 0.4
)

// listRow is one row of a list: a name, and a detail after it at the right,
// such as how many elements a group has. It reports whether it was clicked.
func listRow(name, detail string, selected, dimmed bool) bool {
	width := imgui.ContentRegionAvail().X
	start := imgui.CursorPosX()

	if dimmed {
		imgui.PushStyleColorVec4(imgui.ColText, *imgui.StyleColorVec4(imgui.ColTextDisabled))
	}

	clicked := imgui.SelectableBoolV(name+"##"+name, selected, imgui.SelectableFlagsAllowOverlap, imgui.Vec2{})

	if dimmed {
		imgui.PopStyleColor()
	}

	if detail != "" {
		imgui.SameLineV(start+width-imgui.CalcTextSize(detail).X, 0)
		imgui.TextDisabled(detail)
	}

	return clicked
}

// stateLabel is what a list says of an element the project has done
// something to.
func stateLabel(state elementState) string {
	switch state {
	case elementChanged:
		return "changed"
	case elementNew:
		return "new"
	}

	return ""
}

// unsavedSummary says what a group has unsaved: that it is new, or how many
// elements are changed and made.
func unsavedSummary(group *projectGroup) string {
	if group.fresh {
		return "new"
	}

	changed, made := group.counts()

	var parts []string
	if changed > 0 {
		parts = append(parts, fmt.Sprintf("%d changed", changed))
	}

	if made > 0 {
		parts = append(parts, fmt.Sprintf("%d new", made))
	}

	return strings.Join(parts, ", ")
}

// pickedElement is the group and the element the project shows, and its
// place among the group's elements.
func (a *App) pickedElement() (*genes.ModifierGroup, *genes.PortraitModifier, int, bool) {
	pr := a.project

	group, ok := a.portrait.character.looks.group(pr.group)
	if !ok {
		return nil, nil, 0, false
	}

	at := slices.IndexFunc(group.Modifiers, func(m genes.PortraitModifier) bool { return m.Name == pr.element })
	if at < 0 {
		return group, nil, 0, false
	}

	return group, &group.Modifiers[at], at, true
}

// elementPanel is the Element window of a project: the element picked, its
// changes of the genes to edit, and its weight.
func (a *App) elementPanel() {
	if a.state.mode != modeModifiers {
		return
	}

	a.dockFirstTime(panelElement, panelCharacter, imgui.DirNone, 0)

	defer imgui.End()

	if !imgui.Begin(panelElement) {
		return
	}

	if a.portrait == nil || !a.portrait.loaded() || a.hidden() {
		imgui.TextDisabled("Pick a base first")

		return
	}

	group, modifier, at, ok := a.pickedElement()
	if !ok {
		emptyState("Pick an element of a portrait modifier", "or make a new one")

		return
	}

	pr := a.project
	p := a.portrait
	changed := pr.groups[group.Key]

	state := elementSaved
	if changed != nil {
		state = changed.elements[modifier.Name]
	}

	gui.PushStrongFont()
	imgui.TextUnformatted(group.Key + " / " + modifier.Name)
	gui.PopFont()

	if label := stateLabel(state); label != "" {
		imgui.SameLine()
		gui.WarningText(label)
	}

	dimmedWrapped(a.elementOrigin(modifier, state))
	imgui.Separator()

	// The element is edited as a copy, which takes the place of the
	// project's once anything of it changes; the game's are copied into the
	// project then.
	edited := cloneModifier(modifier)

	if a.geneChanges(group.Key, &edited) {
		project := pr.edit(group)
		project.Modifiers[at] = edited
		project.changed(edited.Name)
		p.character.redress()
	}

	imgui.Separator()
	a.weightRow(&edited)

	imgui.Separator()

	imgui.BeginDisabledV(state == elementSaved)

	if imgui.Button(gui.Iconed(gui.IconReset, "Revert element")) {
		pr.revert(p.modifiers, group.Key, modifier.Name)
		p.character.redress()
	}

	imgui.EndDisabled()

	if state == elementNew {
		imgui.SetItemTooltip("Take the new element away again")
	} else {
		imgui.SetItemTooltip("Set the element back to what the game's files say")
	}

	imgui.SameLine()

	if imgui.Button(gui.Iconed(gui.IconCopy, "Copy as new element...")) {
		a.openNewElement(group.Key, modifier)
	}

	imgui.SameLine()

	imgui.BeginDisabledV(!a.canSaveModifier())

	if imgui.Button(gui.Iconed(gui.IconSave, labelSaveModifier)) {
		a.saveModifier()
	}

	imgui.EndDisabled()
}

// elementOrigin says where an element comes from, and where what is done to
// it goes.
func (a *App) elementOrigin(modifier *genes.PortraitModifier, state elementState) string {
	if state == elementNew || modifier.Source.Origin.Path == "" {
		return "Made in this project. Nothing is written until its portrait modifier is saved."
	}

	origin := modifier.Source.Origin
	where := fmt.Sprintf("%s:%d", origin.File, modifier.Source.Line)

	if a.inGame(origin.Path) {
		return "From the game, " + where + ". Nothing is written until its portrait modifier is saved."
	}

	return fmt.Sprintf("From %s, %s. Nothing is written until its portrait modifier is saved.", origin.Source, where)
}

// The kinds of changes of the genes, as the games' files write them, and the
// modes each takes.
var (
	geneKinds = []string{"accessory", "morph", "color"}

	geneModes = map[string][]string{
		"accessory": {genes.ModifierAdd, genes.ModifierReplace, genes.ModifierModify},
		"morph":     {genes.ModifierAdd, genes.ModifierReplace, genes.ModifierModify, genes.ModifierModifyMultiply},
		"color":     {genes.ModifierReplace, genes.ModifierModify},
	}

	// modeHints say what each mode does, as the games' own example of
	// Europa Universalis 5 describes them.
	modeHints = map[string]string{
		genes.ModifierAdd:            "Added beside the DNA's; an accessory is worn in the place of the DNA's",
		genes.ModifierReplace:        "Takes the place of the DNA's template and strength",
		genes.ModifierModify:         "Added to the DNA's strength, where its template is the one named or none is",
		genes.ModifierModifyMultiply: "Multiplies the DNA's strength (Europa Universalis 5)",
	}
)

// colourModeHints say what each mode does to a colour gene, which has a place
// in a palette rather than a template and a strength.
var colourModeHints = map[string]string{
	genes.ModifierReplace: "Puts the colour at this place of the palette, in the place of the DNA's",
	genes.ModifierModify:  "Moves the DNA's colour across the palette by x and down it by y",
}

// sexTypes are who a change can be for, as the games' files write it, an
// empty one for everyone.
var sexTypes = []string{"", "male", "female", "boy", "girl"}

// geneChanges edits the changes of the genes of an element of a group, and
// reports whether anything changed.
func (a *App) geneChanges(group string, modifier *genes.PortraitModifier) bool {
	changed := false

	gui.PushStrongFont()
	imgui.AlignTextToFramePadding()
	imgui.TextUnformatted(fmt.Sprintf("DNA changes · %d", len(modifier.Genes)))
	gui.PopFont()
	imgui.SameLine()

	imgui.SetCursorPosX(imgui.CursorPosX() + max(imgui.ContentRegionAvail().X-gui.Scaled(140), 0))
	imgui.SetNextItemWidth(-1)

	if imgui.BeginCombo("##add", gui.Iconed(gui.IconAdd, "Add change")) {
		for _, kind := range geneKinds {
			if imgui.SelectableBool(kind) {
				mode := genes.ModifierAdd
				if kind == "color" {
					mode = genes.ModifierReplace
				}

				modifier.Genes = append(modifier.Genes, genes.GeneModifier{Kind: kind, Mode: mode, Value: database.Some(1.0)})
				changed = true
			}
		}

		imgui.EndCombo()
	}

	if len(modifier.Genes) == 0 {
		imgui.TextDisabled("It changes no gene yet")
	}

	removed := -1

	for index := range modifier.Genes {
		imgui.PushIDInt(int32(index))

		edited, remove := a.geneChange(group, modifier.Name, index, &modifier.Genes[index])
		changed = changed || edited || remove

		if remove {
			removed = index
		}

		imgui.PopID()
	}

	if removed >= 0 {
		modifier.Genes = slices.Delete(modifier.Genes, removed, removed+1)
	}

	if a.usesOutfitTags() || len(modifier.OutfitTags) > 0 {
		tags := strings.Join(modifier.OutfitTags, " ")

		imgui.AlignTextToFramePadding()
		imgui.TextUnformatted("outfit_tags")
		imgui.SameLine()
		imgui.SetNextItemWidth(-1)

		if imgui.InputTextWithHint("##outfittags", "none", &tags, 0, nil) {
			modifier.OutfitTags = strings.Fields(tags)
			changed = true
		}
	}

	return changed
}

// usesOutfitTags reports whether any element of the game's tags its outfit,
// as Europa Universalis 5's do and Victoria 3's do not.
func (a *App) usesOutfitTags() bool {
	for _, group := range a.portrait.character.looks.groups {
		for index := range group.Modifiers {
			if len(group.Modifiers[index].OutfitTags) > 0 {
				return true
			}
		}
	}

	return false
}

// geneChange edits one change of a gene of an element of a group, by its
// place among the element's changes, in a box of its own, and reports
// whether it changed and whether it is to be taken away.
func (a *App) geneChange(group, element string, index int, change *genes.GeneModifier) (changed, remove bool) {
	imgui.BeginChildStrV("##change", imgui.Vec2{}, imgui.ChildFlagsBorders|imgui.ChildFlagsAutoResizeY|imgui.ChildFlagsAlwaysUseWindowPadding, 0)
	defer imgui.EndChild()

	gui.PushStrongFont()
	imgui.AlignTextToFramePadding()
	imgui.TextUnformatted(change.Kind)
	gui.PopFont()

	label := gui.Iconed(gui.IconDelete, "")
	imgui.SameLine()
	imgui.SetCursorPosX(imgui.CursorPosX() + max(imgui.ContentRegionAvail().X-imgui.CalcTextSize(label).X-imgui.CurrentStyle().FramePadding().X*2, 0))

	if imgui.Button(label) {
		remove = true
	}

	imgui.SetItemTooltip("Take this change away")

	field := func(name string) {
		imgui.AlignTextToFramePadding()
		imgui.TextUnformatted(name)
		imgui.SameLineV(gui.Scaled(fieldLabelWidth), 0)
		imgui.SetNextItemWidth(-1)
	}

	field("mode")

	if picked, ok := pickOne("##mode", change.Mode, "none", geneModes[change.Kind]); ok {
		change.Mode, changed = picked, true
	}

	hint, ok := modeHints[change.Mode]
	if change.Kind == "color" {
		hint, ok = colourModeHints[change.Mode]
	}

	if ok {
		imgui.SetCursorPosX(gui.Scaled(fieldLabelWidth))
		dimmedWrapped(hint)
	}

	field("gene")

	if picked, ok := a.searchCombo("##gene", change.Gene, "", a.geneKeys(change.Kind)); ok {
		change.Gene, change.Template, changed = picked, "", true
	}

	if change.Kind != "color" {
		field("template")

		if picked, ok := a.searchCombo("##template", change.Template, "none", a.templateNames(change.Kind, change.Gene)); ok {
			change.Template, changed = picked, true
		}
	}

	if change.Kind == "color" && change.Mode == genes.ModifierReplace {
		changed = a.colourPlace(change) || changed
	} else if change.Kind == "color" {
		x, y := float32(change.X.Or(0)), float32(change.Y.Or(0))

		field("x")

		if imgui.SliderFloat("##x", &x, -1, 1) {
			change.X, changed = database.Some(float64(x)), true
		}

		field("y")

		if imgui.SliderFloat("##y", &y, -1, 1) {
			change.Y, changed = database.Some(float64(y)), true
		}
	} else {
		changed = strengthFields(change, field) || changed
	}

	if change.Kind == "accessory" {
		changed = a.accessoryField(group, element, index, change, field) || changed
	}

	field("for")

	for _, sex := range sexTypes {
		label := sex
		if label == "" {
			label = "everyone"
		}

		if toggle(label, change.Type == sex) && change.Type != sex {
			change.Type, changed = sex, true
		}

		imgui.SameLine()
	}

	imgui.NewLine()

	return changed, remove
}

// accessoryField is the accessory a change of an accessory gene dresses the
// base in, out of those of its template for the base's sex. With a value,
// picking one sets the value to the middle of the strengths that pick it,
// which is saved. With a range, the game picks one of those the range covers
// by chance, and picking one of them previews it, which is not saved; see
// looks.strengths. A change of the mode modify adds to the DNA's strength,
// which no accessory can be picked by, and has none. It reports whether the
// change changed.
func (a *App) accessoryField(group, element string, index int, change *genes.GeneModifier, field func(string)) bool {
	p := a.portrait
	c := p.character

	// A file that names the accessory has it drawn whatever the strength.
	if change.Accessory != "" {
		field("accessory")
		imgui.AlignTextToFramePadding()
		imgui.TextUnformatted(change.Accessory)
		imgui.SetItemTooltip("Named in the file, which draws it whatever the strength")

		return false
	}

	if change.Mode == genes.ModifierModify || change.Mode == genes.ModifierModifyMultiply {
		return false
	}

	gene, ok := p.genes.AccessoryGene(change.Gene)
	if !ok {
		return false
	}

	template, ok := templateNamed(gene, change.Template)
	if !ok {
		return false
	}

	choices := template.For(c.sex)

	if spread, ranged := change.Range.Get(); ranged {
		// The list is there even for a range of one accessory, which says what
		// the range dresses the base in.
		picks := choices.Picks(spread)
		if len(picks) == 0 {
			return false
		}

		l := &c.looks

		value, picked := l.strength(group, element, index, spread)
		if !picked {
			value = change.Strength()
		}

		current, _ := choices.Pick(value)

		field("preview")

		if choice, ok := accessoryCombo("##preview", current, picks); ok {
			l.setStrength(group, element, index, choice.At(0.5))
			c.redress()
		}

		imgui.SetItemTooltip(fmt.Sprintf("Which of the %d accessories of the range the base is shown in; the game picks one by chance. It is not saved.", len(picks)))

		return false
	}

	picks := choices.Picks(genes.Range{Min: 0, Max: 1})
	if len(picks) == 0 {
		return false
	}

	current, _ := choices.Pick(change.Value.Or(0))

	field("accessory")

	if choice, ok := accessoryCombo("##accessory", current, picks); ok {
		change.Value, change.ValueScript = database.Some(choice.At(0.5)), database.Opt[database.Span]{}

		return true
	}

	imgui.SetItemTooltip("The accessory the value picks, which picking one sets it to")

	return false
}

// accessoryCombo is a list of the accessories a template picks, by the
// strengths that pick them, to pick one of. It reports the one picked, when
// one is.
func accessoryCombo(id string, current genes.Choice, picks []genes.Picked) (genes.Picked, bool) {
	if !imgui.BeginComboV(id, accessoryLabel(current.Accessory), imgui.ComboFlagsHeightLarge) {
		return genes.Picked{}, false
	}
	defer imgui.EndCombo()

	for at, choice := range picks {
		if imgui.SelectableBoolV(fmt.Sprintf("%s##%d", accessoryLabel(choice.Accessory), at), choice.Choice == current, 0, imgui.Vec2{}) && choice.Choice != current {
			return choice, true
		}
	}

	return genes.Picked{}, false
}

// colourPlace picks where a colour change that replaces the DNA's colour
// puts it, on the palette of its gene as the DNA editor picks a colour, with
// its x and y beneath, from 0 to 1. It reports whether the place changed. A
// gene without a palette to show is set by its numbers alone.
func (a *App) colourPlace(change *genes.GeneModifier) bool {
	p := a.portrait
	changed := false

	place := [2]int32{
		int32(math.Round(change.X.Or(0) * maxGeneValue)),
		int32(math.Round(change.Y.Or(0) * maxGeneValue)),
	}

	if gene, ok := p.genes.ColorGenes.Get(change.Gene); ok {
		if swatch := p.swatches[gene.Color]; swatch != nil {
			if _, _, picked := a.palettePicker(gene, &place, swatch); picked {
				change.X, change.Y = database.Some(float64(place[0])/maxGeneValue), database.Some(float64(place[1])/maxGeneValue)
				changed = true
			}
		}
	}

	xy := [2]float32{float32(change.X.Or(0)), float32(change.Y.Or(0))}

	imgui.AlignTextToFramePadding()
	imgui.TextUnformatted("x, y")
	imgui.SameLineV(gui.Scaled(fieldLabelWidth), 0)
	imgui.SetNextItemWidth(-1)

	if imgui.SliderFloat2V("##place", &xy, 0, 1, "%.3f", imgui.SliderFlagsAlwaysClamp) {
		change.X, change.Y = database.Some(float64(xy[0])), database.Some(float64(xy[1]))
		changed = true
	}

	return changed
}

// fieldLabelWidth is how wide the names of the fields of a change are,
// unscaled.
const fieldLabelWidth = 90

// strengthFields edit the strength of a change: one value, or a range the
// game picks one from by chance. They report whether it changed.
func strengthFields(change *genes.GeneModifier, field func(string)) bool {
	changed := strengthOf(change, field)

	// A value set here takes the place of a script value the file wrote,
	// which would otherwise be written back beside it.
	if changed {
		change.ValueScript = database.Opt[database.Span]{}
	}

	return changed
}

// strengthOf draws the fields of strengthFields, and reports whether they
// changed the strength.
func strengthOf(change *genes.GeneModifier, field func(string)) bool {
	changed := false
	ranged := change.Range.Set

	field("strength")

	// Crusader Kings 3 writes some values as script, which the game works out
	// for the character it draws. It is kept as written unless a value is set.
	if change.ValueScript.Set {
		imgui.TextDisabled("script value, kept as written")
		imgui.SetCursorPosX(gui.Scaled(fieldLabelWidth))
	}

	if toggle("value", !ranged) && ranged {
		change.Value, change.Range = database.Some(change.Strength()), database.Opt[genes.Range]{}
		changed, ranged = true, false
	}

	imgui.SameLine()

	if toggle("range", ranged) && !ranged {
		change.Range, change.Value = database.Some(genes.Range{Min: 0, Max: 1}), database.Opt[float64]{}
		changed, ranged = true, true
	}

	imgui.SetCursorPosX(gui.Scaled(fieldLabelWidth))
	imgui.SetNextItemWidth(-1)

	if ranged {
		spread := change.Range.Value
		values := [2]float32{float32(spread.Min), float32(spread.Max)}

		if imgui.SliderFloat2("##range", &values, 0, 1) {
			change.Range, changed = database.Some(genes.Range{Min: float64(values[0]), Max: float64(values[1])}), true
		}

		return changed
	}

	value := float32(change.Value.Or(0))
	low, high := valueBounds(change.Mode)

	if imgui.SliderFloat("##value", &value, low, high) {
		change.Value, changed = database.Some(float64(value)), true
	}

	return changed
}

// valueBounds are the values a change of a mode takes: a strength from 0 to
// 1 to add or to replace the DNA's with, as a DNA's strength runs; what to add
// to the DNA's strength for modify, which takes it down as well as up; and
// what to multiply it by for modify_multiply, which halves or doubles it at
// most here.
func valueBounds(mode string) (low, high float32) {
	switch mode {
	case genes.ModifierModify:
		return -1, 1
	case genes.ModifierModifyMultiply:
		return 0, 2
	}

	return 0, 1
}

// geneKeys are the keys of the genes of a kind, in order: the special genes
// among them, such as Victoria 3's shirt and legwear, which portrait
// modifiers change though no DNA does.
func (a *App) geneKeys(kind string) []string {
	all := a.portrait.genes

	var keys []string

	switch kind {
	case "accessory":
		keys = append(all.AccessoryGenes.Keys(), all.SpecialAccessoryGenes.Keys()...)
	case "morph":
		keys = append(all.MorphGenes.Keys(), all.SpecialMorphGenes.Keys()...)
	case "color":
		keys = all.ColorGenes.Keys()
	}

	slices.Sort(keys)

	return keys
}

// templateNames are the names of the templates of a gene, in the order
// written.
func (a *App) templateNames(kind, key string) []string {
	all := a.portrait.genes

	var names []string

	switch kind {
	case "accessory":
		if gene, ok := all.AccessoryGene(key); ok {
			for _, template := range gene.Templates {
				names = append(names, template.Name)
			}
		}

	case "morph":
		if gene, ok := all.MorphGene(key); ok {
			for _, template := range gene.Templates {
				names = append(names, template.Name)
			}
		}
	}

	return names
}

// searchCombo is a list of keys to pick one of with a search above it, or
// none where none is named, which it shows as that name. It reports the key
// picked, empty for none, when one is.
func (a *App) searchCombo(id, current, none string, keys []string) (string, bool) {
	shown := current
	if shown == "" {
		shown = none
	}

	if !imgui.BeginComboV(id, shown, imgui.ComboFlagsHeightLarge) {
		return "", false
	}
	defer imgui.EndCombo()

	ws := &a.state.workspace

	if imgui.IsWindowAppearing() {
		ws.listSearch = ""
		imgui.SetKeyboardFocusHere()
	}

	imgui.SetNextItemWidth(-1)
	entered := imgui.InputTextWithHint("##search", gui.Iconed(gui.IconSearch, "Search"), &ws.listSearch, imgui.InputTextFlagsEnterReturnsTrue, nil)

	found := matching(keys, ws.listSearch)

	if entered && len(found) > 0 {
		imgui.CloseCurrentPopup()

		return keys[found[0]], true
	}

	picked, ok := "", false

	if none != "" && imgui.SelectableBoolV(none+"##none", current == "", 0, imgui.Vec2{}) && current != "" {
		picked, ok = "", true
	}

	rows := min(max(len(found), 1), templateRows)
	appearing := imgui.IsWindowAppearing()

	imgui.BeginChildStrV("##keys", imgui.Vec2{Y: float32(rows) * imgui.TextLineHeightWithSpacing()}, 0, 0)

	for _, position := range found {
		key := keys[position]

		if imgui.SelectableBoolV(key, key == current, 0, imgui.Vec2{}) && key != current {
			picked, ok = key, true
			imgui.CloseCurrentPopup()
		}

		if key == current && appearing {
			imgui.SetScrollHereY()
		}
	}

	imgui.EndChild()

	return picked, ok
}

// weightRow says what the weight of an element is, and opens the Weight
// window, which shows when the game uses it.
func (a *App) weightRow(modifier *genes.PortraitModifier) {
	gui.PushStrongFont()
	imgui.AlignTextToFramePadding()
	imgui.TextUnformatted("Weight")
	gui.PopFont()
	imgui.SameLine()
	imgui.TextDisabled(weightSummary(modifier))
	imgui.SameLine()

	label := "When does the game use it?"
	imgui.SetCursorPosX(imgui.CursorPosX() + max(imgui.ContentRegionAvail().X-imgui.CalcTextSize(label).X-imgui.CurrentStyle().FramePadding().X*2, 0))

	if toggle(label, a.state.workspace.showWeight) {
		a.state.workspace.showWeight = !a.state.workspace.showWeight
	}
}

// weightSummary says what a weight starts from and how many conditions
// change it.
func weightSummary(modifier *genes.PortraitModifier) string {
	weight, ok := modifier.Weight.Get()
	if !ok {
		return "none written"
	}

	summary := "base " + formatNumber(weight.Base.Or(0))

	switch weight.Conditions {
	case 0:
		return summary
	case 1:
		return summary + " · 1 condition"
	}

	return fmt.Sprintf("%s · %d conditions", summary, weight.Conditions)
}

// formatNumber writes a number as briefly as it reads.
func formatNumber(value float64) string {
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.3f", value), "0"), ".")
}

// weightWindow shows the weight of the element picked as the game's files
// write it, which the game weighs the element by for a character.
func (a *App) weightWindow() {
	ws := &a.state.workspace
	if !ws.showWeight || a.state.mode != modeModifiers || a.portrait == nil || !a.portrait.loaded() || a.hidden() {
		return
	}

	viewport := imgui.MainViewport()
	centre := imgui.Vec2{X: viewport.WorkPos().X + viewport.WorkSize().X/2, Y: viewport.WorkPos().Y + viewport.WorkSize().Y/2}

	imgui.SetNextWindowPosV(centre, imgui.CondFirstUseEver, imgui.Vec2{X: 0.5, Y: 0.5})
	imgui.SetNextWindowSizeV(gui.ScaledVec2(560, 460), imgui.CondFirstUseEver)

	defer imgui.End()

	if !imgui.BeginV(windowWeight, &ws.showWeight, imgui.WindowFlagsNoDocking) {
		return
	}

	a.trackFocus(windowWeight)

	group, modifier, _, ok := a.pickedElement()
	if !ok {
		imgui.TextDisabled("Pick an element to see its weight")

		return
	}

	pr := a.project

	var (
		text string
		err  error
	)

	if changed, ok := pr.groups[group.Key]; ok {
		text, err = pr.weight(changed, modifier)
	} else {
		text, err = pr.gameWeight(group.Key, modifier)
	}

	gui.PushStrongFont()
	imgui.TextUnformatted(modifier.Name)
	gui.PopFont()

	if weight, ok := modifier.Weight.Get(); ok && weight.Source.Origin.Path != "" {
		imgui.SameLine()
		imgui.TextDisabled(fmt.Sprintf("%s:%d", weight.Source.Origin.File, weight.Source.Line))
	}

	dimmedWrapped(fmt.Sprintf("When the game dresses a character in it: %s. It can be tried on here whatever it says.", weightSummary(modifier)))

	switch {
	case err != nil:
		gui.ErrorText("The weight could not be read: " + err.Error())

		return
	case text == "":
		imgui.TextDisabled("The element is written without a weight")

		return
	}

	imgui.InputTextMultiline("##weight", &text, imgui.Vec2{X: -1, Y: -imgui.FrameHeightWithSpacing()}, imgui.InputTextFlagsReadOnly, nil)

	if imgui.Button(gui.Iconed(gui.IconCopy, "Copy")) {
		imgui.SetClipboardText(text)
	}

	imgui.SameLine()

	if changed := pr.groups[group.Key]; changed != nil && changed.created[modifier.Name] != "" {
		imgui.TextDisabled("New elements get this; write its conditions in the file once it is saved")
	} else {
		imgui.TextDisabled("Kept as it is written when the element is saved")
	}
}
