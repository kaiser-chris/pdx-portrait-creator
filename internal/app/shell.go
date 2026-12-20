package app

import (
	"fmt"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/gui"
)

// Panel and window titles.
//
// Dear ImGui identifies a window by its title and the saved docking layout
// refers to the same strings, so renaming one of these drops the user's stored
// position for that panel.
const (
	panelPreview   = "Portrait"
	panelCharacter = "Character"
	panelLooks     = "Portrait Modifiers###looks"

	// The windows of a portrait modifier project; see workspace.go.
	panelProject = "Modifiers###project"
	panelElement = "Element###element"
	panelBaseDNA = "DNA###projectdna"
	panelWear    = "Worn With###projectwear"
	windowWeight = "Weight###weight"

	windowSettings = "Settings"
	windowProblems = "Problems"
)

// dockNodeFlagsDockSpace is ImGuiDockNodeFlags_DockSpace from imgui_internal.h.
// cimgui-go only generates the public flags, but building a default layout
// needs this one: it marks the root node as able to host a dock space.
const dockNodeFlagsDockSpace imgui.DockNodeFlags = 1 << 10

// sidebarRatio is the share of the window the sidebar takes when the default
// layout is built.
const sidebarRatio = 0.36

// dockSpace covers the remaining viewport with a dock space so every panel can
// be rearranged, tabbed or torn off by the user.
func (a *App) dockSpace() {
	// PassthruCentralNode keeps the central node transparent when no panel is
	// docked into it, so the window background stays visible.
	id := imgui.DockSpaceOverViewportV(0, imgui.MainViewport(), imgui.DockNodeFlagsPassthruCentralNode, a.dockWindowClass)

	if !a.state.layoutBuilt {
		a.state.layoutBuilt = true
		a.buildDefaultLayout(id)
	}
}

// buildDefaultLayout puts the portrait in the middle of the window and the
// character panel beside it. It only runs when there is no saved layout.
func (a *App) buildDefaultLayout(dockSpaceID imgui.ID) {
	imgui.InternalDockBuilderRemoveNode(dockSpaceID)
	imgui.InternalDockBuilderAddNodeV(dockSpaceID, dockNodeFlagsDockSpace)
	imgui.InternalDockBuilderSetNodeSize(dockSpaceID, imgui.MainViewport().WorkSize())

	var sidebar, center imgui.ID
	imgui.InternalDockBuilderSplitNode(dockSpaceID, imgui.DirRight, sidebarRatio, &sidebar, &center)

	imgui.InternalDockBuilderDockWindow(panelPreview, center)
	imgui.InternalDockBuilderDockWindow(panelCharacter, sidebar)
	imgui.InternalDockBuilderDockWindow(panelLooks, sidebar)
	imgui.InternalDockBuilderDockWindow(panelElement, sidebar)

	imgui.InternalDockBuilderFinish(dockSpaceID)
}

// dockFirstTime docks a window the first time it is shown, where the layout,
// saved before it was there, has no place for it: as a tab beside another
// window for no direction, or in a split of that window's node to the side a
// direction says, which ratio of the node takes. A window shown before, or
// one whose neighbour has never been, is left where it is.
//
// It reports false while the window is better not drawn yet: its neighbour
// is there but not docked yet, as a window docked by a split of another only
// is from the frame after, and drawing the window now would leave it
// floating. That is waited for a few frames, and no more, since a neighbour
// can be undocked for good.
func (a *App) dockFirstTime(name, beside string, side imgui.Dir, ratio float32) bool {
	if _, ok := gui.FindWindow(name); ok {
		return true
	}

	if settings := imgui.InternalFindWindowSettingsByID(imgui.InternalImHashStr(name)); settings != nil && settings.CData != nil {
		return true
	}

	neighbour, ok := gui.FindWindow(beside)
	if !ok {
		return true
	}

	if neighbour.DockId() == 0 {
		if a.state.dockWaits == nil {
			a.state.dockWaits = map[string]int{}
		}

		a.state.dockWaits[name]++

		return a.state.dockWaits[name] > dockWaitFrames
	}

	if side == imgui.DirNone {
		imgui.SetNextWindowDockIDV(neighbour.DockId(), imgui.CondFirstUseEver)

		return true
	}

	var at, rest imgui.ID

	imgui.InternalDockBuilderSplitNode(neighbour.DockId(), side, ratio, &at, &rest)
	imgui.InternalDockBuilderDockWindow(name, at)
	imgui.InternalDockBuilderFinish(neighbour.DockId())

	return true
}

// dockWaitFrames is how many frames a window waits for its neighbour to be
// docked before it is drawn where it is.
const dockWaitFrames = 3

func (a *App) menuBar() {
	if !imgui.BeginMainMenuBar() {
		return
	}
	defer imgui.EndMainMenuBar()

	if imgui.BeginMenu("File") {
		if imgui.MenuItemBoolV(gui.Iconed(gui.IconNewPortrait, "New Portrait..."), shortcut("N"), false, a.canStartOver()) {
			a.startOver()
		}

		// Why a new portrait cannot be started, where it cannot.
		if !a.hasFolders() && imgui.IsItemHoveredV(imgui.HoveredFlagsAllowWhenDisabled) {
			imgui.SetTooltip("Add the game's folder in Settings (" + shortcut(",") + ") first")
		}

		imgui.Separator()

		if a.state.mode == modeModifiers {
			if imgui.MenuItemBoolV(gui.Iconed(gui.IconSave, labelSaveModifier), shortcut("S"), false, a.canSaveModifier()) {
				a.saveModifier()
			}

			imgui.Separator()
		}

		if imgui.MenuItemBoolV(gui.Iconed(gui.IconSave, labelSave), shortcut("S"), false, a.canSave()) {
			a.save()
		}

		if imgui.MenuItemBoolV(gui.Iconed(gui.IconSaveAs, labelSaveToFile), shortcut("Shift+S"), false, a.canSave()) {
			a.saveToFile()
		}

		imgui.Separator()

		if imgui.MenuItemBoolV(gui.Iconed(gui.IconCopy, labelCopyScript), "", false, a.canSave()) {
			a.copyScript()
		}

		if imgui.MenuItemBoolV(gui.Iconed(gui.IconCopy, labelCopyString), "", false, a.canSave()) {
			a.copyDNAString()
		}

		if imgui.MenuItemBoolV(gui.Iconed(gui.IconCopy, labelCopyPersistent), "", false, a.canSave()) {
			a.copyPersistentDNA()
		}

		imgui.Separator()

		if imgui.MenuItemBoolV(gui.Iconed(gui.IconCamera, labelExportImage), shortcut("E"), false, a.canExport()) {
			a.openExport()
		}

		imgui.Separator()

		if imgui.MenuItemBoolV(gui.Iconed(gui.IconExit, "Exit"), "Alt+F4", false, true) {
			a.window.RequestClose()
		}

		imgui.EndMenu()
	}

	if imgui.BeginMenu("View") {
		if imgui.MenuItemBoolV(gui.Iconed(gui.IconAddPhoto, labelOpenReference), "", false, a.editing()) {
			a.openReference()
		}

		imgui.Separator()

		imgui.MenuItemBoolPtr(gui.Iconed(gui.IconWarning, "Problems"), "", &a.state.showProblems)

		imgui.EndMenu()
	}

	if imgui.BeginMenu("Settings") {
		imgui.MenuItemBoolPtr(gui.Iconed(gui.IconSettings, "Open Settings"), shortcut(","), &a.state.showSettings)

		imgui.EndMenu()
	}

	if imgui.BeginMenu("Help") {
		if imgui.MenuItemBool(gui.Iconed(gui.IconInfo, "About")) {
			a.state.showAbout = true
		}

		imgui.EndMenu()
	}
}

// statusBar is the strip along the bottom of the window: the latest message
// on the left, how the interface is doing on the right.
func (a *App) statusBar() {
	flags := imgui.WindowFlagsNoScrollbar | imgui.WindowFlagsNoSavedSettings | imgui.WindowFlagsMenuBar

	if imgui.InternalBeginViewportSideBar("##StatusBar", imgui.MainViewport(), imgui.DirDown, imgui.FrameHeight(), flags) {
		if imgui.BeginMenuBar() {
			if a.state.statusError {
				gui.ErrorText(a.state.status)
			} else {
				imgui.TextUnformatted(a.state.status)
			}

			right := fmt.Sprintf("%.0f FPS", imgui.CurrentIO().Framerate())

			var problems string
			if a.portrait != nil && len(a.portrait.diagnostics) > 0 {
				problems = gui.Iconed(gui.IconWarning, fmt.Sprintf("%d problems", len(a.portrait.diagnostics)))
			}

			slow := a.slowWarning()

			// The buttons stand to the left of the rate, each as wide as its
			// label and the padding of a button, placed from the right edge
			// of the bar.
			spacing := imgui.CurrentStyle().ItemSpacing().X
			edge := imgui.CursorPosX() + imgui.ContentRegionAvail().X
			width := func(label string) float32 {
				if label == "" {
					return 0
				}

				return imgui.CalcTextSize(label).X + imgui.CurrentStyle().FramePadding().X*2 + spacing
			}

			// A portrait drawn too slowly says why when pointed at.
			if slow != "" {
				imgui.SameLine()
				imgui.SetCursorPosX(edge - imgui.CalcTextSize(right).X - width(problems) - width(slow) - spacing)

				imgui.PushStyleColorVec4(imgui.ColText, gui.WarningColour())
				imgui.SmallButton(slow)
				imgui.PopStyleColor()
				a.slowTooltip()
			}

			// What went wrong reading the portrait is a click away.
			if problems != "" {
				imgui.SameLine()
				imgui.SetCursorPosX(edge - imgui.CalcTextSize(right).X - width(problems) - spacing)

				if imgui.SmallButton(problems) {
					a.state.showProblems = true
				}
			}

			// Right align the diagnostics.
			imgui.SameLine()
			imgui.SetCursorPosX(edge - imgui.CalcTextSize(right).X)
			imgui.TextDisabled(right)

			imgui.EndMenuBar()
		}

		imgui.End()
	}
}

// handleShortcuts implements the keyboard shortcuts that are not attached to a
// single panel.
func (a *App) handleShortcuts() {
	io := imgui.CurrentIO()

	if io.KeyCtrl() && imgui.IsKeyPressedBool(imgui.KeyComma) {
		a.state.showSettings = !a.state.showSettings
	}

	if io.KeyCtrl() && imgui.IsKeyPressedBool(imgui.KeyN) && a.canStartOver() {
		a.startOver()
	}

	if io.KeyCtrl() && imgui.IsKeyPressedBool(imgui.KeyS) && a.canSaveModifier() {
		a.saveModifier()
	}

	if io.KeyCtrl() && imgui.IsKeyPressedBool(imgui.KeyE) {
		a.openExport()
	}

	if io.KeyCtrl() && imgui.IsKeyPressedBool(imgui.KeyS) && a.canSave() {
		if io.KeyShift() {
			a.saveToFile()
		} else {
			a.save()
		}
	}

	// Escape closes the window on top. While a text field is being edited Dear
	// ImGui uses Escape to revert the edit, so leave it alone then. A popup
	// that was open answers Escape itself. It has closed by now, so what
	// counts is whether one was open when the frame began.
	if imgui.IsKeyPressedBool(imgui.KeyEscape) && !io.WantTextInput() && !a.state.popupWasOpen {
		a.closeFocusedWindow()
	}
}

func (a *App) closeFocusedWindow() {
	switch a.state.focusedWindow {
	case windowSettings:
		a.state.showSettings = false
	case windowProblems:
		a.state.showProblems = false
	case windowWeight:
		a.state.workspace.showWeight = false
	default:
		a.closeReference(a.state.focusedWindow)
	}

	a.state.focusedWindow = ""
}

// aboutPopup names the application and its version, says what it is and
// what it is built with, and credits the works it uses. Help > About asks for
// it by showAbout, and Close or Escape closes it again.
func (a *App) aboutPopup() {
	if a.state.showAbout {
		a.state.showAbout = false
		imgui.OpenPopupStr(popupAbout)
	}

	imgui.SetNextWindowSizeV(gui.ScaledVec2(460, 0), imgui.CondAlways)

	if !imgui.BeginPopupModalV(popupAbout, nil, imgui.WindowFlagsNoResize|imgui.WindowFlagsNoSavedSettings) {
		return
	}
	defer imgui.EndPopup()

	gui.PushStrongFont()
	imgui.TextUnformatted(applicationName + " " + applicationVersion)
	gui.PopFont()

	dimmedWrapped(aboutDescription)

	imgui.Separator()

	dimmedWrapped("Rendered with raylib, interface built with Dear ImGui.")

	gui.PushStrongFont()
	imgui.SeparatorText("Credits")
	gui.PopFont()

	for _, credit := range credits {
		credit.show()
		imgui.Spacing()
	}

	imgui.Separator()

	if imgui.Button("Close") || imgui.IsKeyPressedBool(imgui.KeyEscape) {
		imgui.CloseCurrentPopup()
	}
}

// aboutDescription says what the application is, under its name.
const aboutDescription = "Character portrait editor for Victoria 3 and Europa Universalis 5 mods."

// popupAbout is the title of the About window.
const popupAbout = "About"

// canStartOver reports whether the welcome screen can be opened again: once a
// portrait is loaded, and while neither it nor the picker is open.
func (a *App) canStartOver() bool {
	return a.portrait != nil && a.portrait.loaded() && !a.state.welcome && !a.state.picker.open
}

// startOver opens the welcome screen again, to start the portrait from
// something else, set to the workflow the windows are for.
func (a *App) startOver() {
	a.state.welcome = true
	a.state.welcomeMode = a.state.mode
}

// problemsWindow lists what went wrong reading the portrait.
func (a *App) problemsWindow() {
	if !a.state.showProblems {
		return
	}

	imgui.SetNextWindowSizeV(gui.ScaledVec2(640, 360), imgui.CondFirstUseEver)

	if imgui.BeginV(windowProblems, &a.state.showProblems, imgui.WindowFlagsNoDocking) {
		a.trackFocus(windowProblems)

		if a.portrait == nil || len(a.portrait.diagnostics) == 0 {
			imgui.TextDisabled("Nothing went wrong")
		} else {
			for _, diagnostic := range a.portrait.diagnostics {
				dimmedWrapped(diagnostic.String())
			}
		}
	}

	imgui.End()
}
