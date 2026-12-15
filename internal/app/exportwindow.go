package app

import (
	"fmt"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/gui"
)

// The export window and the labels of its widgets the interface tests look
// for.
const (
	popupExport       = "Export Image"
	labelExportImage  = "Export Image..."
	labelExportButton = "Export..."
	labelBackground   = "Background colour"
)

// openExport opens the export window, where there is a portrait to export.
func (a *App) openExport() {
	if a.canExport() {
		a.state.export.show = true
	}
}

// exportWindow lets the user pick the view to export and a background, and
// export it.
func (a *App) exportWindow() {
	settings := &a.state.export

	if settings.show {
		settings.show = false

		if a.canExport() {
			imgui.OpenPopupStr(popupExport)
		}
	}

	imgui.SetNextWindowSizeV(gui.ScaledVec2(360, 0), imgui.CondAppearing)

	open := true
	if !imgui.BeginPopupModalV(popupExport, &open, imgui.WindowFlagsNoSavedSettings|imgui.WindowFlagsAlwaysAutoResize) {
		return
	}
	defer imgui.EndPopup()

	imgui.SeparatorText("View")

	for index, view := range exportViews {
		if imgui.RadioButtonBool(view.label, settings.view == index) {
			settings.view = index
		}
	}

	imgui.SeparatorText("Background")

	imgui.Checkbox(labelBackground, &settings.background)

	if imgui.IsItemHovered() {
		imgui.SetTooltip("Without one, what the character leaves of the picture is transparent")
	}

	if settings.background {
		imgui.SameLine()
		imgui.ColorEdit3V("##exportBackground", &settings.backgroundColour, imgui.ColorEditFlagsNoLabel|imgui.ColorEditFlagsNoInputs)
	}

	imgui.Spacing()

	width, height := desktopResolution()
	imgui.TextDisabled(fmt.Sprintf("Drawn at the desktop's resolution, %dx%d.", width, height))

	imgui.Spacing()

	imgui.BeginDisabledV(!a.canExport())

	if imgui.Button(labelExportButton) {
		a.askWhereToExport()
		imgui.CloseCurrentPopup()
	}

	imgui.EndDisabled()

	imgui.SameLine()

	if imgui.Button("Cancel") || !open || imgui.IsKeyPressedBool(imgui.KeyEscape) {
		imgui.CloseCurrentPopup()
	}
}
