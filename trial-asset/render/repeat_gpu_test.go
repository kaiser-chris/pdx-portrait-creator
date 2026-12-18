//go:build uitest

package render

import (
	"image"
	"math"
	"runtime"
	"testing"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Trial only: draws one picture again and again and says which of the two
// passes it differs in.
func TestRepeat(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	const size = 96
	var first *image.RGBA
	var firstHeld [patternPictures][]float32
	pictures, differing, pixels, inFirst, onlySecond, logged := 0, 0, 0, 0, 0, 0
	for window := 0; window < 3; window++ {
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
			uploaded, err := renderer.Upload(source)
			if err != nil {
				t.Fatal(err)
			}
			defer uploaded.Unload()
			for round := 0; round < 25; round++ {
				viewer := renderer.NewViewer(size, size)
				viewer.Frame(uploaded.Min, uploaded.Max)
				viewer.Rotate(0.6, 0.2)
				rl.BeginDrawing()
				viewer.Draw(uploaded)
				rl.EndDrawing()
				got := viewer.Image()
				viewer.Unload()
				var held [patternPictures][]float32
				for index, picture := range renderer.patterns.target.pictures {
					read := rl.LoadImageFromTexture(picture)
					held[index] = append([]float32(nil), unsafe.Slice((*float32)(read.Data), size*size*4)...)
					rl.UnloadImage(read)
				}
				pictures++
				if first == nil {
					first, firstHeld = got, held
					continue
				}
				changed := 0
				for index := range held {
					for at := range held[index] {
						if math.Float32bits(held[index][at]) != math.Float32bits(firstHeld[index][at]) {
							changed++
							if logged < 12 {
								logged++
								t.Logf("window %d round %d first pass, picture %d pixel %d,%d channel %d: %v then %v", window, round, index, at/4%size, at/4/size, at%4, firstHeld[index][at], held[index][at])
							}
						}
					}
				}
				bad := 0
				for y := 0; y < size; y++ {
					for x := 0; x < size; x++ {
						a, b := first.RGBAAt(x, y), got.RGBAAt(x, y)
						if a == b {
							continue
						}
						bad++
						if logged < 24 {
							logged++
							// The pictures are stored from the bottom up, the image from the top.
							at := ((size-1-y)*size + x) * 4
							t.Logf("window %d round %d drawn at %d,%d: %v then %v; normal %v then %v; material %v then %v; left neighbour %v", window, round, x, y, a, b,
								firstHeld[1][at:at+4], held[1][at:at+4], firstHeld[2][at:at+4], held[2][at:at+4], got.RGBAAt(x-1, y))
						}
					}
				}
				if changed > 0 {
					inFirst++
				}
				if bad > 0 {
					differing++
					pixels += bad
					if changed == 0 {
						onlySecond++
					}
				}
			}
		}()
	}
	t.Logf("RESULT %d of %d pictures differ, in %d pixels; the first pass differs in %d; only the second in %d", differing, pictures, pixels, inFirst, onlySecond)
}
