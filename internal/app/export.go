package app

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Exporting draws the portrait into a picture of the desktop's resolution and
// writes it as a PNG, as the model viewer's export does: the window picks the
// view and the background, a dialog asks where to, the next frame draws it,
// and a goroutine writes the file.

// exportView is a view the export draws.
type exportView struct {
	// name is the view's part of a file name, and label what the export
	// window calls it.
	name, label string

	// front draws the character from straight in front with all of it in
	// the picture; otherwise the view is drawn as the panel shows it.
	front bool
}

var (
	currentView = exportView{name: "current", label: "Current view"}
	frontView   = exportView{name: "front", label: "Front, whole character", front: true}
)

// exportViews are the views the export window offers.
var exportViews = []exportView{currentView, frontView}

// pngFiles are the pictures an export is written as.
var pngFiles = fileFilter{name: "PNG images", patterns: []string{"*.png"}}

// exporting is the export window's choices and the export under way.
type exporting struct {
	// show opens the export window on the next frame.
	show bool

	// view is the view picked, by its index in exportViews.
	view int

	// background fills what the character leaves of the picture with
	// backgroundColour; without it, that is transparent.
	background       bool
	backgroundColour [3]float32

	// pending is the export to draw on the next frame, and writing the
	// picture being written, which says how that went.
	pending *exportRequest
	writing chan exportResult
}

func newExporting() exporting {
	return exporting{backgroundColour: [3]float32{1, 1, 1}}
}

// exportRequest is an export the user has asked for and said where to.
type exportRequest struct {
	name       string
	view       exportView
	background rl.Color
	file       string
}

type exportResult struct {
	message string
	err     error
}

// canExport reports whether there is a portrait on view to export and no
// export under way.
func (a *App) canExport() bool {
	return a.editing() && !a.hidden() && a.state.export.pending == nil && a.state.export.writing == nil
}

// exportName is what the files of an export are named after: the identifier
// of the character, or "portrait" for one without.
func (a *App) exportName() string {
	if identifier := a.portrait.basis.identifier; identifier != "" {
		return identifier
	}

	return "portrait"
}

// askWhereToExport asks for the file to export the view picked to; the
// next frame draws it once the user answered.
func (a *App) askWhereToExport() {
	if !a.canExport() {
		return
	}

	settings := &a.state.export
	request := &exportRequest{name: a.exportName(), view: exportViews[settings.view], background: rl.Blank}

	if settings.background {
		request.background = colourRGBA(settings.backgroundColour)
	}

	proposed := uniqueExportPath(a.exportFolder(), request.name, request.view.name)

	a.ask(fileRequest{title: "Export Portrait", start: proposed, save: true, overwrite: true, filter: pngFiles}, func(path string) {
		request.file = withPNGExtension(path)
		a.state.export.pending = request
	})
}

// drawExport draws the export asked for, if any, and starts writing it. It
// runs while raylib drawing is active, before the portrait is drawn for the
// panel, which puts the viewer back to the panel's size.
func (a *App) drawExport() {
	request := a.state.export.pending
	if request == nil {
		return
	}

	a.state.export.pending = nil

	p := a.portrait
	if p == nil || !p.loaded() {
		a.setError("Nothing exported: no portrait is on view")

		return
	}

	width, height := desktopResolution()

	var picture *image.RGBA
	if request.view.front {
		picture = p.Front(width, height, request.background)
	} else {
		picture = p.Picture(width, height, request.background)
	}

	a.rememberExportFolder(filepath.Dir(request.file))
	a.setStatus("Exporting %s...", request.name)

	written := make(chan exportResult, 1)
	a.state.export.writing = written

	go func() {
		if err := writeExportPNG(request.file, picture); err != nil {
			written <- exportResult{err: err}

			return
		}

		written <- exportResult{message: fmt.Sprintf("Exported the %s of %s to %s", strings.ToLower(request.view.label), request.name, request.file)}
	}()
}

// pollExport says how writing an export went, once it has.
func (a *App) pollExport() {
	writing := a.state.export.writing
	if writing == nil {
		return
	}

	select {
	case result := <-writing:
		a.state.export.writing = nil

		if result.err != nil {
			warn(result.err)
			a.setError("Could not export: %v", result.err)
		} else {
			a.setStatus("%s", result.message)
		}

	default:
	}
}

// desktopResolution is the resolution of the monitor the window is on, which
// an export is drawn at; 1920 by 1080 when none is known.
func desktopResolution() (width, height int32) {
	monitor := rl.GetCurrentMonitor()
	width, height = int32(rl.GetMonitorWidth(monitor)), int32(rl.GetMonitorHeight(monitor))

	if width <= 0 || height <= 0 {
		return 1920, 1080
	}

	return width, height
}

func writeExportPNG(path string, picture image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	if err := png.Encode(file, picture); err != nil {
		_ = file.Close()

		return fmt.Errorf("write %s: %w", path, err)
	}

	return file.Close()
}

// uniqueExportPath is where a view of a character is proposed to be written
// in a folder: <name>_<view>.png, or with _1, _2 and so on before the
// extension when a file of that name is in the folder already.
func uniqueExportPath(folder, name, view string) string {
	for number := 0; ; number++ {
		file := safeFileName(name) + "_" + view
		if number > 0 {
			file += fmt.Sprintf("_%d", number)
		}

		path := filepath.Join(folder, file+".png")
		if !fileExists(path) {
			return path
		}
	}
}

// safeFileName replaces what a file name cannot hold on Windows.
func safeFileName(name string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < ' ' {
			return '_'
		}

		return r
	}, name)
}

// withPNGExtension adds .png to a file name the user typed without it.
func withPNGExtension(path string) string {
	if strings.EqualFold(filepath.Ext(path), ".png") {
		return path
	}

	return path + ".png"
}

// exportFolder is where the dialog of an export starts: where the last
// export went, or the user's pictures.
func (a *App) exportFolder() string {
	if folder := a.settings.ExportFolder; folder != "" && folderExists(folder) {
		return folder
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	if pictures := filepath.Join(home, "Pictures"); folderExists(pictures) {
		return pictures
	}

	return home
}

// rememberExportFolder keeps where an export went for the next one, in the
// settings file too. Failing to keep it costs nothing but the convenience,
// so it is only reported.
func (a *App) rememberExportFolder(folder string) {
	if a.settings.ExportFolder == folder {
		return
	}

	a.settings.ExportFolder = folder

	if err := a.store.Save(a.settings); err != nil {
		warn(err)
	}
}

func folderExists(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.IsDir()
}

func colourRGBA(value [3]float32) rl.Color {
	channel := func(c float32) uint8 { return uint8(min(max(c, 0), 1)*255 + 0.5) }

	return rl.Color{R: channel(value[0]), G: channel(value[1]), B: channel(value[2]), A: 255}
}
