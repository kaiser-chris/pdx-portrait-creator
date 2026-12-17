//go:build uitest

package app

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kaiser-chris/pdx-asset-go/studio"
)

// An export of the front view has the whole character in the picture, with a
// margin, wherever the panel's camera is; one of the current view is drawn
// from the panel's camera. Both are of the desktop's resolution, and the panel
// is drawn at its own size again after.
func TestExport(t *testing.T) {
	game := os.Getenv("PDX_GAME_DIR")
	if game == "" {
		t.Skip("set PDX_GAME_DIR to the game folder to run this test")
	}

	settings := fmt.Sprintf(`{"Folders":[{"Name":"game","Path":%q}],"InterfaceScale":1}`, game)

	application, _ := startApp(t, settings)
	defer application.Close()

	dialogs := &fakeDialogs{}
	application.dialogs = dialogs

	waitForPortrait(t, application)

	p := application.portrait
	if !p.loaded() {
		t.Fatalf("no portrait: %v", p.problem)
	}

	if application.canExport() {
		t.Error("Export is offered over the welcome screen")
	}

	application.state.welcome = false
	application.Step()

	if !application.canExport() {
		t.Fatal("Export is not offered for the portrait on view")
	}

	// Close in on the face, so that most of the character is out of the
	// panel's view.
	p.FrameFace()
	p.Viewer.Zoom(4)
	application.Step()

	panelWidth, panelHeight := p.Viewer.Size()
	width, height := desktopResolution()
	folder := t.TempDir()

	export := func(view int, name string) *image.RGBA {
		t.Helper()

		application.state.export.view = view
		dialogs.answers = []string{filepath.Join(folder, name)}

		application.askWhereToExport()
		answerDialog(t, application)

		deadline := time.Now().Add(30 * time.Second)
		for application.state.export.pending != nil || application.state.export.writing != nil {
			if time.Now().After(deadline) {
				t.Fatal("the export was not written")
			}

			application.Step()
		}

		if asked := dialogs.lastAsked(); !asked.save || !asked.overwrite {
			t.Errorf("the dialog asked %+v, want a file to write over", asked)
		}

		file, err := os.Open(filepath.Join(folder, name+".png"))
		if err != nil {
			t.Fatalf("%v; status %q", err, application.state.status)
		}
		defer file.Close()

		decoded, err := png.Decode(file)
		if err != nil {
			t.Fatal(err)
		}

		picture, ok := decoded.(*image.RGBA)
		if !ok {
			picture = image.NewRGBA(decoded.Bounds())
			for y := range decoded.Bounds().Dy() {
				for x := range decoded.Bounds().Dx() {
					picture.Set(x, y, decoded.At(x, y))
				}
			}
		}

		if size := picture.Bounds().Size(); size.X != int(width) || size.Y != int(height) {
			t.Errorf("the %s view is %v, want the desktop's %dx%d", name, size, width, height)
		}

		if afterWidth, afterHeight := p.Viewer.Size(); afterWidth != panelWidth || afterHeight != panelHeight {
			t.Errorf("the panel's picture is %dx%d after the export, want %dx%d", afterWidth, afterHeight, panelWidth, panelHeight)
		}

		return picture
	}

	front := export(1, "front")

	bounds, ok := studio.Outline(front)
	size := [2]int32{width, height}

	switch {
	case !ok:
		t.Error("the front view is empty")
	case reachesEdge(bounds, size):
		t.Errorf("the front view's character reaches %v, an edge of %v", bounds, size)
	default:
		filled := max(float64(bounds.Dx())/float64(width), float64(bounds.Dy())/float64(height))
		if filled < studio.FrontFill-0.05 || filled > studio.FrontFill+0.02 {
			t.Errorf("the character fills %.2f of the front view, want about %.2f", filled, studio.FrontFill)
		}
	}

	// Close in on the face, the current view is cut off by the edges of the
	// picture.
	current := export(0, "current")

	if bounds, ok := studio.Outline(current); !ok || !reachesEdge(bounds, size) {
		t.Errorf("the current view's character reaches %v, want it cut off as the panel shows it", bounds)
	}

	if application.settings.ExportFolder != folder {
		t.Errorf("the export folder kept is %q, want %q", application.settings.ExportFolder, folder)
	}
}

// reachesEdge reports whether an outline reaches an edge of a picture.
func reachesEdge(bounds image.Rectangle, size [2]int32) bool {
	return bounds.Min.X <= 0 || bounds.Min.Y <= 0 || bounds.Max.X >= int(size[0]) || bounds.Max.Y >= int(size[1])
}
