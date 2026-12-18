package main

import (
	"fmt"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/kaiser-chris/pdx-asset-go/studio"
)

func init() { runtime.LockOSThread() }

func main() {
	rl.SetTraceLogLevel(rl.LogInfo)
	rl.InitWindow(800, 600, "probe")
	fmt.Println("READY", rl.IsWindowReady())
	_, err := studio.New()
	fmt.Println("STUDIO", err)
}
