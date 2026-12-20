package gui

import "testing"

// A saved position is used only while enough of the window's top is on a
// monitor to drag it by.
func TestOverlaps(t *testing.T) {
	const x, y, width, height = 0, 0, 1920, 1080

	for _, test := range []struct {
		placement Placement
		want      bool
	}{
		{Placement{X: 100, Y: 100, Width: 800, Height: 600}, true},
		// Partly off the left or the right edge, with its title bar on it.
		{Placement{X: -600, Y: 100, Width: 800, Height: 600}, true},
		{Placement{X: 1800, Y: 100, Width: 800, Height: 600}, true},
		// Too far to the left or the right, as on a monitor since unplugged.
		{Placement{X: -2000, Y: 100, Width: 800, Height: 600}, false},
		{Placement{X: 1900, Y: 100, Width: 800, Height: 600}, false},
		// The title bar above the top, or too near the bottom.
		{Placement{X: 100, Y: -50, Width: 800, Height: 600}, false},
		{Placement{X: 100, Y: 1000, Width: 800, Height: 600}, false},
	} {
		if got := Overlaps(test.placement, x, y, width, height); got != test.want {
			t.Errorf("Overlaps(%+v) = %v, want %v", test.placement, got, test.want)
		}
	}
}

// A window is centred on its monitor, and made to fit one it is too large for,
// so that it never starts outside of it.
func TestCentred(t *testing.T) {
	for _, test := range []struct {
		name                      string
		x, y, width, height       int
		wantX, wantY, wantW, want int
	}{
		{"with room", 0, 0, 1920, 1080, 240, 90, 1440, 900},
		{"on a second monitor", -1920, 200, 1920, 1080, -1680, 290, 1440, 900},
		{"on a small screen", 0, 0, 1024, 768, 51, 38, 921, 691},
		{"on a low screen", 0, 0, 1920, 800, 240, 40, 1440, 720},
	} {
		got := Centred(1440, 900, test.x, test.y, test.width, test.height)
		if want := (Placement{X: test.wantX, Y: test.wantY, Width: test.wantW, Height: test.want}); got != want {
			t.Errorf("%s: got %+v, want %+v", test.name, got, want)
		}
	}
}
