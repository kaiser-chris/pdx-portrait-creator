// Package app is the application shell: the window, its panels and the state
// they share.
//
// The interface is built with Dear ImGui through internal/gui, and the
// portrait will be drawn by raylib into an offscreen target that the preview
// panel samples. Panels are described from scratch every frame, so the whole
// interface is a function of the state in this package.
package app

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"time"

	"github.com/AllenDang/cimgui-go/imgui"
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/kaiser-chris/pdx-portrait-creator/assets"
	"github.com/kaiser-chris/pdx-portrait-creator/internal/config"
	"github.com/kaiser-chris/pdx-portrait-creator/internal/gui"
)

const (
	applicationName = "PDX Portrait Creator"

	defaultWindowWidth  = 1440
	defaultWindowHeight = 900

	minimumWindowWidth  = 800
	minimumWindowHeight = 600
)

// App owns the window and the state its panels read and write.
type App struct {
	window   *gui.Window
	store    config.Store
	settings *config.Settings
	state    state

	// dialogs asks the user for files and folders.
	dialogs fileDialogs

	// input feeds extra input into Dear ImGui each frame, after the
	// platform's. It is only ever set by the interface tests, to click and
	// type.
	input func()

	// listed is told where every list with a search was laid out, by its
	// id, for the interface tests to click it; nil otherwise.
	listed func(id string, low, high imgui.Vec2)

	// portrait is what the portrait panel shows. It is nil when the 3D view
	// could not be started.
	portrait *portrait

	// swatchTextures are the palettes uploaded for the interface to draw, by
	// the pixels they were uploaded from; see swatchTexture.
	swatchTextures map[*image.RGBA]imgui.TextureRef

	// references are the pictures dropped onto the window to model a
	// portrait on; see references.go.
	references references

	// project is the portrait modifier project, which keeps what it changes
	// through every base it is worn by; see project.go.
	project *project

	// opening is the character the application was started with, until it is
	// opened; see open.go.
	opening *Opening

	// graphics is the name of the graphics chip the window draws with,
	// which the warning of a slow portrait names.
	graphics string

	// dockWindowClass is handed to the dock space every frame. cimgui-go
	// dereferences that argument even when it is nil, so one default instance
	// is allocated for the lifetime of the application instead.
	dockWindowClass *imgui.WindowClass
}

// Options changes how the application starts. The zero value is what a user
// gets; the interface tests fill it in.
type Options struct {
	// ConfigDir holds the settings and the saved layout. Empty means the user's
	// configuration directory.
	ConfigDir string

	// Hidden runs the application without showing its window.
	Hidden bool

	// Opening is a character to open in the place of the welcome screen.
	Opening *Opening

	// Problem is what went wrong reading the command line, which is shown
	// once the window is up: a release on Windows has no console to say it on.
	Problem error

	// Executable is the path of the application, which is kept in the settings
	// for other programs to start it by. Empty keeps none, so that a test
	// does not leave its own.
	Executable string
}

// Run starts the application and returns when its window has been closed.
func Run(options Options) error {
	application, err := New(options)
	if err != nil {
		return err
	}

	application.window.Run(application.frameSpec())

	return nil
}

// New creates the window and everything the application needs. It must be
// called from the main goroutine.
func New(options Options) (*App, error) {
	store, err := openStore(options.ConfigDir)
	if err != nil {
		return nil, err
	}

	settings, err := store.Load()
	if err != nil {
		// A settings file that cannot be read should not keep the application
		// from starting: it comes up with defaults and says so in the status
		// bar, and the user can repair it from the settings window.
		warn(err)
	}

	application := &App{
		store:    store,
		settings: settings,
		state:    newState(settings),
		project:  newProject(),
		opening:  options.Opening,
	}
	if err != nil {
		application.state.status = "Settings could not be loaded, using defaults"
	} else {
		application.rememberExecutable(options.Executable)
	}

	application.state.layoutBuilt = fileExists(store.LayoutPath())

	// A window without its icon is still a window, so an icon that cannot be
	// read is reported and the default one kept.
	icon, err := png.Decode(bytes.NewReader(assets.Icon))
	if err != nil {
		warn(fmt.Errorf("decode the application icon: %w", err))
	}

	application.window = gui.NewWindow(gui.Config{
		Title:      applicationName,
		Width:      defaultWindowWidth,
		Height:     defaultWindowHeight,
		MinWidth:   minimumWindowWidth,
		MinHeight:  minimumWindowHeight,
		LayoutFile: store.LayoutPath(),
		Icon:       icon,
		Hidden:     options.Hidden,
	})

	// The window opens maximized the first time, and after that the way it
	// was closed. The scale is asked for here as well as every frame, so that
	// the first frame is already drawn at it rather than the one after.
	placement := loadPlacement(store.PlacementPath())
	if placement.Width == 0 || placement.Height == 0 {
		application.window.SizeForScale(defaultWindowWidth, defaultWindowHeight, application.interfaceScale())
	}

	application.window.Place(placement, options.Hidden)
	application.window.SetScale(application.interfaceScale())
	application.dialogs = systemDialogs{parent: dialogParent()}

	application.dockWindowClass = imgui.NewWindowClass()
	application.graphics = graphicsName()

	// The 3D view needs the OpenGL context the window just created. Without
	// it the rest of the application still works, so a view that cannot be
	// started is reported rather than refused.
	application.portrait, err = newPortrait()
	if err != nil {
		warn(err)
		application.state.status = "The 3D view could not be started"
	}

	application.window.OnShutdown(func() {
		savePlacement(store.PlacementPath(), application.window.Placement())

		if application.portrait != nil {
			application.portrait.Unload()
		}

		application.dockWindowClass.Destroy()
	})

	application.startPortrait()

	// Without a folder there is nothing to open a character with, and the
	// welcome screen asks for one; it is opened once the portrait is loaded.
	if options.Opening != nil && application.portrait != nil && application.hasFolders() {
		application.state.welcome = false
	}

	if options.Problem != nil {
		warn(options.Problem)
		application.setError("%v", options.Problem)
	}

	return application, nil
}

// Step runs exactly one frame. The interface tests advance the application
// with it.
func (a *App) Step() {
	a.window.Step(a.frameSpec())
}

// Close closes the window and releases everything that needs the OpenGL
// context.
func (a *App) Close() {
	a.window.Close()
}

func (a *App) frameSpec() gui.Frame {
	return gui.Frame{Offscreen: a.offscreen, Input: a.feed, UI: a.frame}
}

// feed hands Dear ImGui the input the interface tests play, if any.
func (a *App) feed() {
	if a.input != nil {
		a.input()
	}
}

// offscreen draws what the interface shows of the GPU's own drawing, before
// the interface samples it.
func (a *App) offscreen() {
	a.pollPortrait()

	// An export draws into the viewer's picture at a size of its own, so it
	// goes first, and the portrait is drawn again at the panel's after it.
	a.drawExport()

	if a.portrait != nil {
		a.portrait.draw()
	}
}

func openStore(dir string) (config.Store, error) {
	if dir == "" {
		return config.UserStore()
	}

	return config.NewStore(dir)
}

// frame builds one frame of the interface.
//
// The order matters: the menu bar and the status bar claim their strip of the
// viewport first, so the dock space that follows covers exactly what is left.
func (a *App) frame() {
	a.pollDialog()
	a.pollDroppedFiles()
	a.pollReferences()
	a.pollExport()
	a.expireError()

	// The rate is judged on the frames of a portrait being drawn, which is
	// what makes them slow, in a window that is not minimized, which may
	// draw few.
	a.state.frameRate.frame(time.Now(), a.portrait != nil && a.portrait.loaded() && !rl.IsWindowMinimized())

	// Checked every frame so that "Automatic" follows the window from one
	// monitor to another. Nothing happens unless the scale actually changes.
	a.window.SetScale(a.interfaceScale())

	a.state.popupWasOpen = imgui.IsPopupOpenStrV("", imgui.PopupFlagsAnyPopup)

	a.menuBar()
	a.statusBar()
	a.dockSpace()

	a.syncLooks()

	a.previewPanel()
	a.characterPanel()
	a.looksPanel()
	a.projectPanel()
	a.wearPanel()
	a.baseDNAPanel()
	a.elementPanel()
	a.weightWindow()
	a.newElementPopup()
	a.newGroupPopup()
	a.saveModifierPopups()

	a.settingsWindow()
	a.aboutPopup()
	a.exportWindow()
	a.problemsWindow()
	a.welcomeWindow()
	a.pickerWindow()
	a.referenceWindows()
	a.renamePopup()

	a.handleShortcuts()
}

// trackFocus records which closable window the user interacted with last so
// that Escape closes the one on top.
func (a *App) trackFocus(title string) {
	if imgui.IsWindowFocusedV(imgui.FocusedFlagsRootAndChildWindows) {
		a.state.focusedWindow = title
	}
}

// setStatus replaces the message shown in the status bar.
func (a *App) setStatus(format string, args ...any) {
	a.state.status = fmt.Sprintf(format, args...)
	a.state.statusError = false
	a.state.statusSince = time.Now()
}

// setError replaces the message shown in the status bar with one of
// something that went wrong, which is drawn in red, and goes away after
// errorShownFor, so that it is not taken for something still wrong long
// after it was put right.
func (a *App) setError(format string, args ...any) {
	a.setStatus(format, args...)
	a.state.statusError = true
}

// errorShownFor is how long the status bar shows an error.
const errorShownFor = 10 * time.Second

// expireError clears an error from the status bar once it has been shown
// long enough.
func (a *App) expireError() {
	if a.state.statusError && time.Since(a.state.statusSince) >= errorShownFor {
		a.state.status, a.state.statusError = "", false
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// warn reports a non fatal problem. The application keeps running.
func warn(err error) {
	_, _ = fmt.Fprintf(os.Stderr, "pdx-portrait-creator: %v\n", err)
}
