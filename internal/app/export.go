package app

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/kaiser-chris/pdx-asset-go/render"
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
		picture = p.drawFront(width, height, request.background)
	} else {
		picture = p.drawCurrent(width, height, request.background)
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

// drawCurrent draws the portrait as the panel shows it, into a picture of a
// size of its own. The camera sees as much from top to bottom as in the
// panel, and as far to the sides as the picture's shape lets it.
func (p *portrait) drawCurrent(width, height int32, background rl.Color) *image.RGBA {
	viewer := p.viewer
	kept := viewer.Background

	defer func() { viewer.Background = kept }()

	viewer.Resize(width, height)
	viewer.Background = background
	viewer.Draw(p.models()...)

	return viewer.Image()
}

// drawFront draws the whole character from straight in front, in a viewer of
// its own so that the panel's view is left as it is.
//
// No box says where the character reaches once it is posed and wearing its
// props, so the camera is fitted to what it actually draws: the character's
// outline is drawn small, and the camera moved and zoomed until the outline
// fills the picture, with a margin, and touches none of its edges.
func (p *portrait) drawFront(width, height int32, background rl.Color) *image.RGBA {
	models := p.models()

	box := p.figureBox()
	viewer := p.renderer.NewViewer(1, 1)

	defer viewer.Unload()

	viewer.Look = p.viewer.Look
	viewer.FieldOfView = 0
	viewer.Frame(box[0], box[1])
	viewer.Reset()

	fitFront(viewer, models, probeSize(width, height))

	viewer.Resize(width, height)
	viewer.Background = background
	viewer.Draw(models...)

	return viewer.Image()
}

// The fitting of the front view: how much of the picture the character
// fills, along whichever side it reaches furthest on, the longest side of
// the outline drawn to fit it by, and how many times at most it is drawn.
const (
	frontFill      = 0.9
	probeLongest   = 640
	maxFrontProbes = 8
)

// probeSize is the size the outline is drawn at: the shape of the picture,
// no larger than probeLongest.
func probeSize(width, height int32) [2]int32 {
	scale := min(float64(probeLongest)/float64(max(width, height, 1)), 1)

	return [2]int32{max(int32(float64(width)*scale+0.5), 1), max(int32(float64(height)*scale+0.5), 1)}
}

// fitFront moves and zooms the camera of a viewer until the outline of the
// models fills frontFill of the picture and touches none of its edges.
//
// The outline is drawn without the lighting, whose shadows and ambient
// occlusion change nothing of where the character is and take time, over a
// transparent background, so that whatever is not transparent is the
// character.
func fitFront(viewer *render.Viewer, models []*render.Model, size [2]int32) {
	look := viewer.Look
	defer func() { viewer.Look, viewer.Background = look, rl.Blank }()

	viewer.Look.Lighting = nil
	viewer.Background = rl.Blank
	viewer.Resize(size[0], size[1])

	for range maxFrontProbes {
		viewer.Draw(models...)

		bounds, ok := opaqueBounds(viewer.Image())
		if !ok {
			return
		}

		// Cut off at an edge: how far it reaches beyond is unknown, so the
		// camera backs away and looks again.
		if touchesEdge(bounds, size) {
			viewer.Zoom(0.5)

			continue
		}

		right, down, zoom := frontCorrection(bounds, size)
		if right == 0 && down == 0 && zoom > 0.99 && zoom < 1.01 {
			return
		}

		perPixel := viewer.UnitsPerPixel()
		viewer.Pan(right*perPixel, -down*perPixel)
		viewer.Zoom(zoom)
	}
}

// frontCorrection is how far the middle of an outline lies from the middle
// of a picture, in pixels right and down, and how much larger it has to be
// drawn to fill frontFill of the picture.
func frontCorrection(bounds image.Rectangle, size [2]int32) (right, down, zoom float64) {
	right = float64(bounds.Min.X+bounds.Max.X)/2 - float64(size[0])/2
	down = float64(bounds.Min.Y+bounds.Max.Y)/2 - float64(size[1])/2

	filled := max(float64(bounds.Dx())/float64(size[0]), float64(bounds.Dy())/float64(size[1]))

	// Within half a pixel the outline is as near the middle as it can be.
	if right > -0.5 && right < 0.5 {
		right = 0
	}

	if down > -0.5 && down < 0.5 {
		down = 0
	}

	return right, down, frontFill / filled
}

// touchesEdge reports whether an outline reaches an edge of a picture.
func touchesEdge(bounds image.Rectangle, size [2]int32) bool {
	return bounds.Min.X <= 0 || bounds.Min.Y <= 0 || bounds.Max.X >= int(size[0]) || bounds.Max.Y >= int(size[1])
}

// opaqueThreshold is the least alpha a pixel counts as drawn with, which
// leaves out the faintest edges of what is translucent.
const opaqueThreshold = 8

// opaqueBounds is the smallest rectangle holding every pixel of a picture
// that is not transparent, and whether there is any.
func opaqueBounds(picture *image.RGBA) (image.Rectangle, bool) {
	bounds := picture.Bounds()
	found := image.Rectangle{Min: bounds.Max, Max: bounds.Min}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if picture.RGBAAt(x, y).A < opaqueThreshold {
				continue
			}

			found.Min.X, found.Min.Y = min(found.Min.X, x), min(found.Min.Y, y)
			found.Max.X, found.Max.Y = max(found.Max.X, x+1), max(found.Max.Y, y+1)
		}
	}

	return found, !found.Empty()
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
