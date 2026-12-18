// Trial only: opens one window of a size and says it lived.
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func init() { runtime.LockOSThread() }

func main() {
	w, _ := strconv.Atoi(os.Args[1])
	h, _ := strconv.Atoi(os.Args[2])
	rl.SetTraceLogLevel(rl.LogError)
	flags := uint32(rl.FlagWindowResizable | rl.FlagMsaa4xHint)
	if os.Args[3] == "hidden" {
		flags |= rl.FlagWindowHidden
	}
	rl.SetConfigFlags(flags)
	rl.InitWindow(int32(w), int32(h), "probe")
	for i := 0; i < 5; i++ {
		rl.BeginDrawing()
		rl.EndDrawing()
	}
	at := rl.GetWindowPosition()
	fmt.Printf("LIVED at %v size %dx%d\n", at, rl.GetScreenWidth(), rl.GetScreenHeight())
	rl.CloseWindow()
}
