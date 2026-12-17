//go:build uitest

package app

import (
	"fmt"
	"os"
	"testing"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-asset-go/studio"
)

// player plays a user to the application through its input seam: where the
// pointer is and whether it is down, and the text and keys of the next
// frame.
type player struct {
	application *App
	lists       map[string][2]imgui.Vec2

	mouse imgui.Vec2
	down  bool
	text  string
	keys  []imgui.Key
}

// play attaches a player to an application, which from then on tells it
// where its lists with a search are.
func play(t *testing.T, application *App) *player {
	t.Helper()

	user := &player{application: application, lists: map[string][2]imgui.Vec2{}, mouse: imgui.Vec2{X: -10000, Y: -10000}}

	application.input = user.feed
	application.listed = func(id string, low, high imgui.Vec2) { user.lists[id] = [2]imgui.Vec2{low, high} }

	t.Cleanup(func() { application.input, application.listed = nil, nil })

	return user
}

// feed hands Dear ImGui what the player does this frame.
func (u *player) feed() {
	io := imgui.CurrentIO()
	io.SetMousePos(u.mouse)
	io.SetMouseButtonDown(0, u.down)

	for _, key := range u.keys {
		io.AddKeyEvent(key, true)
		io.AddKeyEvent(key, false)
	}

	u.keys = nil

	if u.text != "" {
		io.AddInputCharactersUTF8(u.text)
		u.text = ""
	}
}

// search opens the list of an id, types a search into it and takes the
// first entry found with Enter.
func (u *player) search(t *testing.T, id, text string) {
	t.Helper()

	place, ok := u.lists[id]
	if !ok {
		t.Fatalf("no list %s was laid out", id)
	}

	u.mouse = imgui.Vec2{X: (place[0].X + place[1].X) / 2, Y: (place[0].Y + place[1].Y) / 2}
	u.application.Step()
	u.down = true
	u.application.Step()
	u.down = false
	u.application.Step()

	if !imgui.IsPopupOpenStrV("", imgui.PopupFlagsAnyPopupId|imgui.PopupFlagsAnyPopupLevel) {
		t.Fatalf("clicking the list %s at %v opened nothing", id, u.mouse)
	}

	// The search takes the keyboard the frame after the list opens.
	u.application.Step()

	u.text = text
	u.application.Step()

	if u.application.state.listSearch != text {
		t.Fatalf("the list %s searches for %q, want %q typed into it", id, u.application.state.listSearch, text)
	}

	u.keys = []imgui.Key{imgui.KeyEnter}
	u.application.Step()
	u.application.Step()
}

// The game's cameras and animations are lists with a search: what is typed
// into them picks the first entry that holds it with Enter, and an animation
// is found by its variant's name as well as its set's.
func TestSearchTheStagingLists(t *testing.T) {
	folder := os.Getenv("PDX_GAME_DIR")
	if folder == "" {
		t.Skip("set PDX_GAME_DIR to the game folder to run this test")
	}

	application, _ := startApp(t, fmt.Sprintf(`{"Folders":[{"Name":"game","Path":%q}],"InterfaceScale":1}`, folder))
	defer application.Close()

	waitForPortrait(t, application)
	application.state.welcome = false

	user := play(t, application)
	application.Step()
	application.Step()

	p := application.portrait

	cameras := p.Staging.CameraKeys()
	if len(cameras) == 0 {
		t.Skip("the game has no cameras")
	}

	wanted := cameras[len(cameras)/2]
	user.search(t, "##camera", wanted)

	if first := cameras[matching(cameras, wanted)[0]]; p.Staging.Camera != first {
		t.Errorf("searching the cameras for %s picked %q, want %s", wanted, p.Staging.Camera, first)
	}

	var variant studio.Choice

	for _, choice := range p.Animation.Choices(p.Sex) {
		if choice.Variant != "" {
			variant = choice

			break
		}
	}

	if variant.Variant == "" {
		return
	}

	var labels []string
	for _, choice := range p.Animation.Choices(p.Sex) {
		labels = append(labels, choice.Label())
	}

	user.search(t, "##animation", variant.Variant)

	first := p.Animation.Choices(p.Sex)[matching(labels, variant.Variant)[0]]
	if p.Animation.None || p.Animation.Set != first.Set || p.Animation.Variant != first.Variant {
		t.Errorf("searching the animations for %s plays %s / %s, want %s", variant.Variant, p.Animation.Set, p.Animation.Variant, first.Label())
	}
}
