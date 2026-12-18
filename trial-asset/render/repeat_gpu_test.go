//go:build uitest

package render

import (
	"image"
	"runtime"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Trial only: draws one picture again and again and says where it differs.
func TestRepeat(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	for _, kind := range []string{"patterned", "plain"} {
		var first [2]*image.RGBA
		pictures, differing, pixels, logged := 0, 0, 0, 0
		for window := 0; window < 4; window++ {
			func() {
				rl.SetTraceLogLevel(rl.LogError)
				rl.SetConfigFlags(rl.FlagWindowHidden)
				rl.InitWindow(64, 64, "repeat")
				defer rl.CloseWindow()
				renderer, err := newRenderer(true)
				if err != nil {
					t.Fatal(err)
				}
				defer renderer.Unload()
				source := accessoryQuad(t, [4]byte{255, 0, 0, 0})
				source.Parts[0].Shader = "portrait_attachment_pattern"
				if kind == "plain" {
					source.Parts[0].Accessory = nil
				}
				uploaded, err := renderer.Upload(source)
				if err != nil {
					t.Fatal(err)
				}
				defer uploaded.Unload()
				for round := 0; round < 15; round++ {
					for at, size := range []int32{64, 96} {
						viewer := renderer.NewViewer(size, size)
						viewer.Frame(uploaded.Min, uploaded.Max)
						viewer.Rotate(0.6, 0.2)
						rl.BeginDrawing()
						viewer.Draw(uploaded)
						rl.EndDrawing()
						got := viewer.Image()
						viewer.Unload()
						pictures++
						if first[at] == nil {
							first[at] = got
							b := image.Rectangle{}
							for y := 0; y < int(size); y++ {
								for x := 0; x < int(size); x++ {
									if got.RGBAAt(x, y).A != 0 {
										b = b.Union(image.Rect(x, y, x+1, y+1))
									}
								}
							}
							t.Logf("%s size %d drawn within %v", kind, size, b)
							continue
						}
						var held []rl.Vector4
						bad := 0
						for y := 0; y < int(size); y++ {
							for x := 0; x < int(size); x++ {
								a, b := first[at].RGBAAt(x, y), got.RGBAAt(x, y)
								if a == b {
									continue
								}
								bad++
								if logged < 25 {
									logged++
									if held == nil && kind == "patterned" {
										picture := rl.LoadImageFromTexture(renderer.patterns.target.pictures[0])
										for _, c := range rl.LoadImageColors(picture) {
											held = append(held, rl.ColorNormalize(c))
										}
										rl.UnloadImage(picture)
									}
									var pass, flipped any
									if held != nil {
										pass, flipped = held[y*int(size)+x], held[(int(size)-1-y)*int(size)+x]
									}
									t.Logf("%s window %d round %d size %d at %d,%d: %v then %v; first pass %v or %v", kind, window, round, size, x, y, a, b, pass, flipped)
								}
							}
						}
						if bad > 0 {
							differing++
							pixels += bad
						}
					}
				}
			}()
		}
		t.Logf("RESULT %s: %d of %d pictures differ, in %d pixels", kind, differing, pictures, pixels)
	}
}
