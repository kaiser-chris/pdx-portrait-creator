package app

import (
	"time"

	characters "github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/game"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/config"
)

// folderEntry is one row of the settings window's folder table. The settings
// window edits these copies and only writes them back when the user saves, so
// abandoning an edit cannot corrupt the stored configuration.
type folderEntry struct {
	Name string
	Path string
}

// state is everything the interface remembers between frames that is not worth
// persisting to disk.
type state struct {
	// Windows that float above the docking layout.
	showSettings bool
	showAbout    bool

	// focusedWindow is the closable window the user touched most recently.
	// Escape closes that one.
	focusedWindow string

	// layoutBuilt tracks whether the default docking layout has been applied.
	// It starts true when a saved layout exists so that a user's arrangement is
	// not overwritten on startup.
	layoutBuilt bool

	// Settings window buffers.
	interfaceScale float32
	folders        []folderEntry

	// games are the games of the folders typed into the folder table, by
	// path; see detected.
	games map[string]game.Game

	// popupWasOpen records whether a popup, such as the list of a combo box,
	// was open as the frame began, which decides who a press of Escape was
	// meant for.
	popupWasOpen bool

	// dialog is the file dialog that is open, if one is.
	dialog *pendingDialog

	// renameAsked opens the question a DNA saved into its own file under a
	// new identifier asks; see saving.go.
	renameAsked bool

	// status is the message shown in the status bar, statusError says it
	// tells of something that went wrong, which it is drawn in red for, and
	// statusSince is when it was set: an error goes away after a while.
	status      string
	statusError bool
	statusSince time.Time

	// identifierAlert is when a save was refused for the want of a good
	// identifier, which the identifier field blinks in red for a while
	// after; see saving.go.
	identifierAlert time.Time

	// welcome is set while the welcome screen is wanted, which it is when
	// the application starts, and picker is the picker of a starting point.
	welcome bool
	picker  picker

	// clipboard is the DNA the welcome screen last found on the clipboard;
	// see clipboard.go.
	clipboard clipboardState

	// category is the position of the category the character panel lists,
	// and geneSearch what it searches every gene for instead.
	category   int
	geneSearch string

	// listSearch is what the list open searches for, of templates, of
	// environments, of cameras or of animations; see searchList.
	listSearch string

	// showProblems shows the window of what went wrong reading the portrait.
	showProblems bool

	// mode is the workflow the windows are for, and welcomeMode the one the
	// welcome screen starts; see workspace.go.
	mode, welcomeMode workflow

	// characterLooks are the looks of the character being made, kept while
	// a portrait modifier project dresses the base its own way, and
	// characterView how its portrait was looked at.
	characterLooks characters.Looks
	characterView  portraitView

	// looks is what the Portrait Modifiers window remembers; see looksui.go.
	looks lookState

	// workspace is what the windows of a portrait modifier project remember;
	// see workspace.go.
	workspace workspaceState

	// ethnicityBoxes outlines on the palettes where the ethnicity picks its
	// colours from.
	ethnicityBoxes bool

	// selectCharacter is how many frames more the character panel is
	// brought to the front of the tabs it shares: making a character starts
	// with its DNA, and the Portrait Modifiers window beside it comes later.
	selectCharacter int

	// selectProject is the same for the Modifiers window of a project, which
	// is shown before the Worn With and the DNA tabs beside it.
	selectProject int

	// dockWaits are how many frames each window shown for the first time has
	// waited for its neighbour to be docked; see dockFirstTime.
	dockWaits map[string]int

	// frameRate judges whether the portrait is drawn fast enough; see
	// slow.go.
	frameRate frameRate

	// export is the export window's choices and the export under way;
	// see export.go.
	export exporting
}

// selectFrames is how many frames the character panel is brought forward
// for, which outlasts a window appearing beside it.
const selectFrames = 3

// portraitView is how the portrait is looked at: framed as the whole figure
// or as the face, or through a camera of the game's, by its key.
type portraitView struct {
	figure bool
	camera string
}

func newState(settings *config.Settings) state {
	current := state{status: "Ready", welcome: true, ethnicityBoxes: true, selectCharacter: selectFrames, export: newExporting()}

	current.loadFrom(settings)

	return current
}

// loadFrom resets the settings window buffers to the stored configuration.
func (s *state) loadFrom(settings *config.Settings) {
	s.interfaceScale = settings.InterfaceScale
	s.games = nil

	s.folders = make([]folderEntry, 0, len(settings.Folders))
	for _, folder := range settings.Folders {
		s.folders = append(s.folders, folderEntry{Name: folder.Name, Path: folder.Path})
	}
}

// folderGame is the game the folder in a row of the folder table is read as:
// the game it is for, or for a mod that gives no sign of its game, the game
// of the folders above it, as game.Of reads the whole list. Unknown for a
// folder that holds no game files.
func (s *state) folderGame(index int) game.Game {
	if s.detected(s.folders[index].Path) == game.Unknown {
		return game.Unknown
	}

	for above := index; above >= 0; above-- {
		switch detected := s.detected(s.folders[above].Path); detected {
		case game.EuropaUniversalis5, game.CrusaderKings3:
			return detected
		}
	}

	return game.Victoria3
}

// detected is the game a folder is laid out as. Telling it looks at a handful
// of folders on disk, too many to look at for every row in every frame, so
// it is remembered by path until the table is filled from the settings
// again. The paths typed on the way to the one meant are remembered too,
// which costs too little to be worth sparing.
func (s *state) detected(path string) game.Game {
	if found, ok := s.games[path]; ok {
		return found
	}

	if s.games == nil {
		s.games = map[string]game.Game{}
	}

	found := game.Detect(path)
	s.games[path] = found

	return found
}
