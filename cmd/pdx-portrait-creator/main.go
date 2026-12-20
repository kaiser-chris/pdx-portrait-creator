// Command pdx-portrait-creator is a character portrait editor for Paradox
// games.
//
// It takes a character to open: a working file of pdx-portrait, a file with a
// DNA in it, or a DNA string.
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/app"
)

func init() {
	// raylib creates the window and the OpenGL context on the calling thread
	// and both have to stay there, so the main goroutine is pinned before
	// anything else runs.
	runtime.LockOSThread()
}

func main() {
	opening, err := app.ParseArguments(os.Args[1:], os.Stderr)
	if errors.Is(err, app.ErrUsage) {
		os.Exit(2)
	}

	// A path that cannot be told is only missing from the settings.
	executable, _ := os.Executable()

	if err := app.Run(app.Options{Opening: opening, Problem: err, Executable: executable}); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "pdx-portrait-creator: %v\n", err)
		os.Exit(1)
	}
}
