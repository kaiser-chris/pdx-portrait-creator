//go:build uitest

package app

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AllenDang/cimgui-go/imgui"
	portraits "github.com/kaiser-chris/pdx-asset-go/portrait"
	characters "github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/game"

	"github.com/kaiser-chris/pdx-asset-go/render"
	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/gui"
)

// startApp runs the real application in a hidden window, with the settings
// file given, or none when it is empty.
func startApp(t *testing.T, settings string) (*App, string) {
	t.Helper()

	// raylib and OpenGL belong to the thread that created the window, and a
	// test runs on a goroutine the scheduler may move between threads.
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)

	dir := t.TempDir()

	if settings != "" {
		if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(settings), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	application, err := New(Options{ConfigDir: dir, Hidden: true})
	if err != nil {
		t.Fatalf("start the application: %v", err)
	}

	return application, dir
}

// The application starts in a hidden window, draws a few frames and closes
// again, writing its layout into the configuration folder as it does.
func TestApplicationStartsAndCloses(t *testing.T) {
	application, dir := startApp(t, "")

	for range 3 {
		application.Step()
	}

	application.Close()

	if !fileExists(filepath.Join(dir, "layout.ini")) {
		t.Error("the layout was not saved when the window closed")
	}
}

// The interface scale stored in the settings is the one the interface is
// drawn at from the first frame on.
func TestStoredInterfaceScaleIsApplied(t *testing.T) {
	application, _ := startApp(t, `{"Folders":[],"InterfaceScale":1.5}`)
	defer application.Close()

	application.Step()

	if got := application.window.Scale(); got != 1.5 {
		t.Errorf("interface scale = %v, want the stored 1.5", got)
	}
}

// A settings file that cannot be read does not keep the application from
// starting: it comes up with the defaults and says so.
func TestBrokenSettingsStartWithTheDefaults(t *testing.T) {
	application, _ := startApp(t, `{"Folders": [`)
	defer application.Close()

	application.Step()

	if len(application.settings.Folders) != 0 {
		t.Errorf("folders = %+v, want none", application.settings.Folders)
	}

	if application.state.status != "Settings could not be loaded, using defaults" {
		t.Errorf("status = %q, want it to say the settings were not loaded", application.state.status)
	}
}

// The settings window draws, with folders in it, without upsetting Dear
// ImGui's checks on the window and table stacks.
func TestSettingsWindowDraws(t *testing.T) {
	application, _ := startApp(t, `{"Folders":[{"Name":"game","Path":"C:\\Games\\Victoria 3\\game"}]}`)
	defer application.Close()

	application.state.showSettings = true

	for range 3 {
		application.Step()
	}

	if !application.state.showSettings {
		t.Error("the settings window closed by itself")
	}
}

// Help > About opens a window over everything else, which credits every work
// the application uses, and Escape closes it again.
func TestAboutWindow(t *testing.T) {
	application, _ := startApp(t, "")
	defer application.Close()

	open := func() bool {
		return imgui.IsPopupOpenStrV("", imgui.PopupFlagsAnyPopupId|imgui.PopupFlagsAnyPopupLevel)
	}

	application.state.showAbout = true
	application.Step()
	application.Step()

	if _, ok := gui.FindWindow(popupAbout); !ok || !open() {
		t.Fatal("Help > About opened no window")
	}

	for _, credit := range credits {
		if credit.work == "" || credit.notice == "" || credit.url == "" {
			t.Errorf("credit %+v leaves something out", credit)
		}
	}

	io := imgui.CurrentIO()
	io.AddKeyEvent(imgui.KeyEscape, true)
	application.Step()
	io.AddKeyEvent(imgui.KeyEscape, false)
	application.Step()

	if open() {
		t.Error("the About window is still open after Escape")
	}
}

// waitForPortrait steps the application until its portrait has finished
// loading, one way or the other.
func waitForPortrait(t *testing.T, application *App) {
	t.Helper()

	deadline := time.Now().Add(time.Minute)

	for application.portrait.loading {
		if time.Now().After(deadline) {
			t.Fatal("the portrait did not finish loading within a minute")
		}

		application.Step()
	}

	// One more frame, so that what was loaded is drawn.
	application.Step()
}

// A folder that holds no body is reported in the panel, and the application
// carries on.
func TestPortraitOfAFolderWithoutABody(t *testing.T) {
	folder := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folder, "gfx"), 0o755); err != nil {
		t.Fatal(err)
	}

	settings := fmt.Sprintf(`{"Folders":[{"Name":"empty","Path":%q}]}`, folder)

	application, _ := startApp(t, settings)
	defer application.Close()

	if application.portrait == nil {
		t.Fatal("the 3D view did not start")
	}

	waitForPortrait(t, application)

	if application.portrait.problem == nil || application.portrait.loaded() {
		t.Errorf("problem %v, loaded %v; want the missing entity reported", application.portrait.problem, application.portrait.loaded())
	}

	if !strings.Contains(application.state.status, "could not be loaded") {
		t.Errorf("status = %q", application.state.status)
	}
}

// installed is what the installed-game tests look for in a game, which each
// game names its own way.
type installed struct {
	// nose is the gene of the nose changed: the size of the nose where the
	// game has one, which Europa Universalis 5 does not.
	nose string

	// aged are morph genes that age the face, drawn on an old man. Crusader
	// Kings 3 ages a face by the age presets of its other genes, and has none
	// of its own.
	aged []string

	// ethnicity is an ethnicity that gives the hair a colour, and character
	// a character with hair, drawn with the head.
	ethnicity, character string
}

// installedGames are what the installed-game tests look for, by game.
var installedGames = map[game.Game]installed{
	game.Victoria3: {
		nose: "gene_nose_size", aged: []string{"gene_crowfeet", "gene_old_forehead"},
		ethnicity: "caucasian_blond", character: "dna_abraham_lincoln",
	},
	game.EuropaUniversalis5: {
		nose: "gene_nose_width", aged: []string{"gene_aging_eyes", "gene_aging_forehead"},
		ethnicity: "european_nordic_blonde_ethnicity", character: "eng_oliver_cromwell",
	},
	game.CrusaderKings3: {
		nose: "gene_bs_nose_size", ethnicity: "caucasian_blond", character: "200500_knut_eriksson",
	},
}

// installedOf is what the installed-game tests look for in a game, Victoria
// 3's for one not told apart.
func installedOf(of game.Game) installed {
	if data, ok := installedGames[of]; ok {
		return data
	}

	return installedGames[game.Victoria3]
}

// With the game configured, the male body and head are loaded, morphed by
// the genes of a character and drawn into the portrait panel. It is skipped
// unless PDX_GAME_DIR points at the game.
func TestPortraitOfTheInstalledGame(t *testing.T) {
	game := os.Getenv("PDX_GAME_DIR")
	if game == "" {
		t.Skip("set PDX_GAME_DIR to the game folder to run this test")
	}

	settings := fmt.Sprintf(`{"Folders":[{"Name":"game","Path":%q}],"InterfaceScale":1}`, game)

	application, _ := startApp(t, settings)
	defer application.Close()

	waitForPortrait(t, application)

	if application.portrait.problem != nil || !application.portrait.loaded() {
		t.Fatalf("problem %v, loaded %v", application.portrait.problem, application.portrait.loaded())
	}

	// The panel sized the picture to itself, and the body is in it.
	width, height := application.portrait.viewer.Size()
	if width < 100 || height < 100 {
		t.Errorf("the picture is %dx%d, want it sized to the panel", width, height)
	}

	picture := application.portrait.viewer.Image()

	drawn := 0
	for index := 3; index < len(picture.Pix); index += 4 {
		if picture.Pix[index] > 0 {
			drawn++
		}
	}

	if drawn < int(width*height)/20 {
		t.Errorf("%d of %d pixels of the picture drawn", drawn, width*height)
	}

	// The head stays seated on the body once its genes have shaped it: the
	// joint it is attached by is where the body's is. Crusader Kings 3's
	// additive animations, measured from where the mesh rests rather than
	// from their own clips, once lifted it thousands of units above the
	// body, stretching the neck into a pole.
	for range 30 {
		application.Step()
	}

	if links := application.portrait.data.Assembly.Links(); len(links) > 0 {
		_, body, bodyOK := application.portrait.body.JointPosition(links[0].Parent)
		_, head, headOK := application.portrait.head.JointPosition(links[0].Child)

		distance := math.Sqrt(float64((body[0]-head[0])*(body[0]-head[0]) + (body[1]-head[1])*(body[1]-head[1]) + (body[2]-head[2])*(body[2]-head[2])))
		if !bodyOK || !headOK || distance > 5 {
			t.Errorf("the head's %s is at %v, %.1f from the body's %s at %v, want it seated there", links[0].Child, head, distance, links[0].Parent, body)
		}
	}

	// The eyes, the eyelashes and the teeth were found and drawn with the
	// head.
	for _, diagnostic := range application.portrait.diagnostics {
		if strings.HasPrefix(diagnostic.Subject, "gene ") {
			t.Errorf("a part of the head is missing: %s", diagnostic)
		}
	}

	// The portrait starts from scratch: the template ethnicity, every gene
	// at its first template at 127, as the game's portrait editor shows it,
	// and the welcome screen asks what to start from.
	portrait := application.portrait
	if portrait.basis.kind != basisScratch || portrait.basis.ethnicity == nil || portrait.basis.ethnicity.Key != portraits.TemplateEthnicity {
		t.Errorf("basis = %+v, want %s from scratch", portrait.basis, portraits.TemplateEthnicity)
	}

	if !application.state.welcome {
		t.Error("the welcome screen is not shown at the start")
	}

	application.state.welcome = false

	character := portrait.character

	for _, morph := range character.Morphs {
		if morph.Value != 127 || morph.Template != 0 && morph.Gene.Templates[morph.Template].Index != 0 {
			t.Errorf("%s is at %s %d, want its first template at 127", morph.Gene.Key, morph.Gene.Templates[morph.Template].Name, morph.Value)
		}

		// Every gene of the game has a category and a name.
		if categories[morph.Category].id == characters.CategoryOther {
			t.Errorf("%s is not catalogued", morph.Gene.Key)
		}
	}

	for _, accessory := range character.Accessories {
		if !accessory.Hidden && categories[accessory.Category].id == characters.CategoryOther {
			t.Errorf("%s is not catalogued", accessory.Gene.Key)
		}
	}

	if character.lists(characters.OtherCategory()) {
		t.Error("Other is listed, with every gene of the game catalogued")
	}

	morphing := 0

	var nose *characters.Morph

	noseGene := installedOf(portrait.data.Game).nose

	for index := range character.Morphs {
		morph := &character.Morphs[index]
		if morph.Drawn {
			morphing++
		}

		if morph.Gene.Key == noseGene {
			nose = morph
		}

		// The chin is shaped by an additive animation rather than a blend
		// shape.
		if morph.Gene.Key == "gene_chin_forward" && !morph.Drawn {
			t.Error("gene_chin_forward is not drawn")
		}
	}

	if len(character.Morphs) < 50 || morphing < len(character.Morphs)/3 || nose == nil || !nose.Drawn {
		t.Fatalf("%d morph genes, %d of them drawn, the nose %+v", len(character.Morphs), morphing, nose)
	}

	// Changing a gene changes the picture, and is counted as a change in its
	// category.
	before := portrait.viewer.Image()
	nose.Value = characters.MaxValue
	character.changed = true
	application.Step()

	if changed := differingPixels(before, portrait.viewer.Image()); changed == 0 {
		t.Error("changing the size of the nose changed nothing drawn")
	}

	if keys, counts := character.Changes(); !keys[noseGene] || counts[nose.Category] != 1 || len(keys) != 1 {
		t.Errorf("changes = %v, %v; want the nose alone", keys, counts)
	}

	character.resetGene(noseGene)

	if nose.Value != characters.NeutralValue {
		t.Errorf("the nose is at %d after resetting it, want %d", nose.Value, characters.NeutralValue)
	}

	highlighted(t, application, nose)
	stagedInEnvironments(t, application)
	animated(t, application)

	// Turning the camera turns the body.
	portrait.viewer.Rotate(1, 0)
	application.Step()

	if portrait.viewer.Yaw != 1 {
		t.Errorf("yaw = %v after turning by 1", portrait.viewer.Yaw)
	}

	// The panel draws every category, a search, and a search that finds
	// nothing.
	for index := range categories {
		application.state.category = index
		application.Step()
	}

	for _, search := range []string{"nose", "nothing at all"} {
		application.state.geneSearch = search
		application.Step()
	}

	application.state.geneSearch = ""

	agedDecals(t, application)
	startingPoints(t, application)
}

// highlighted checks that pointing at a gene highlights what it moves, once
// it has been pointed at for long enough, and that the highlight goes when
// nothing is pointed at.
func highlighted(t *testing.T, application *App, nose *characters.Morph) {
	t.Helper()

	portrait := application.portrait

	// The portrait stands still, so that only the highlight changes what is
	// drawn.
	portrait.animation.none = true
	portrait.animation.restart(portrait.sex)

	defer func() {
		portrait.animation.none = false
		portrait.animation.restart(portrait.sex)
	}()

	portrait.highlight.enabled = true
	portrait.frameFace()
	application.Step()

	plain := portrait.viewer.Image()

	for range highlightDelay + 2 {
		portrait.highlight.point(nose.Gene.Key, []string{nose.Gene.Key})
		application.Step()
	}

	measured, ok := portrait.highlight.measured[portrait.highlight.shown]
	if !ok || measured.furthest <= 0 {
		t.Fatalf("highlighting %s measured %+v", nose.Gene.Key, measured)
	}

	if changed := differingPixels(plain, portrait.viewer.Image()); changed < 100 {
		t.Errorf("highlighting the nose changes %d pixels, want it to show", changed)
	}

	if dump := os.Getenv("PDX_DUMP_DIR"); dump != "" {
		if err := writePNG(filepath.Join(dump, "portrait_highlight_nose.png"), portrait.viewer.Image()); err != nil {
			t.Error(err)
		}
	}

	// Held, as while its slider is dragged, the gene is pointed at but the
	// portrait is shown plain.
	portrait.highlight.point(nose.Gene.Key, []string{nose.Gene.Key})
	portrait.highlight.hold()
	application.Step()

	if changed := differingPixels(plain, portrait.viewer.Image()); changed != 0 {
		t.Errorf("%d pixels differ while the highlight is held", changed)
	}

	// Nothing pointed at: the highlight goes.
	application.Step()
	application.Step()

	if changed := differingPixels(plain, portrait.viewer.Image()); changed != 0 {
		t.Errorf("%d pixels still differ once nothing is pointed at", changed)
	}
}

// stagedInEnvironments checks that the portrait is lit by the game's standard environment
// by default, with its lights and its cubemap, that the studio lights it
// otherwise, and that a camera of the game moves the view.
func stagedInEnvironments(t *testing.T, application *App) {
	t.Helper()

	portrait := application.portrait
	staging := &portrait.staging

	if staging.environment != staging.grading.defaultEnvironment || len(staging.cameraKeys()) == 0 {
		t.Fatalf("environment %q, %d cameras; want %s and the game's cameras", staging.environment, len(staging.cameraKeys()), staging.grading.defaultEnvironment)
	}

	// The cubemap is read off the thread that draws.
	deadline := time.Now().Add(30 * time.Second)

	for application.Step(); len(staging.reading) > 0; application.Step() {
		if time.Now().After(deadline) {
			t.Fatal("the cubemap was not read within half a minute")
		}
	}

	// Victoria 3 tonemaps by the ACES curve, the others by the Uncharted
	// curve their settings shape.
	lighting := staging.lighting(portrait)
	if lighting == nil || len(lighting.Lights) == 0 || lighting.Environment == nil || lighting.Shadow == nil {
		t.Fatalf("lighting = %+v, want the environment's lights, cubemap and shadow", lighting)
	}

	if aces := portrait.data.Game == game.Victoria3; lighting.ACES != aces || (lighting.Tonemap != nil) == aces {
		t.Errorf("ACES %v, tonemap %+v; want %v tonemapped as it is", lighting.ACES, lighting.Tonemap, portrait.data.Game)
	}

	// The ambient occlusion is drawn where the settings ask for it, in a game
	// graded with it.
	ssao, ok := staging.settings.SSAO.Get()
	if asked := ok && ssao.Enabled && staging.grading.occludes; asked != (lighting.Occlusion != nil) {
		t.Errorf("occlusion %+v, want one %v as the settings and the grading ask", lighting.Occlusion, asked)
	}

	portrait.animation.paused = true
	application.Step()

	lit := portrait.viewer.Image()

	staging.environment = ""
	application.Step()

	if staging.lighting(portrait) != nil {
		t.Error("no environment picked lights with one")
	}

	if changed := differingPixels(lit, portrait.viewer.Image()); changed < 1000 {
		t.Errorf("the studio lights the portrait as the environment does, %d pixels apart", changed)
	}

	// A camera of the game stands where it says, and framing lets go of it.
	staging.camera = "camera_body"
	portrait.frame()

	if fov := portrait.viewer.FieldOfView; fov != 20 {
		t.Errorf("camera_body sees %v degrees, want its 20", fov)
	}

	staging.environment, staging.camera = staging.grading.defaultEnvironment, ""
	portrait.animation.paused = false
	portrait.frame()
	application.Step()
}

// startingPoints checks that the portrait can start from an ethnicity, which
// gives it the ethnicity's colours, and from a character, whose hair and
// beard are drawn with the head, and that changing the sex loads a woman.
func startingPoints(t *testing.T, application *App) {
	t.Helper()

	portrait := application.portrait
	data := installedOf(portrait.data.Game)

	application.openPicker(pickEthnicities)
	application.pick(data.ethnicity)
	application.Step()

	if portrait.basis.kind != basisEthnicity || portrait.basis.key != data.ethnicity {
		t.Errorf("basis = %+v, want %s", portrait.basis, data.ethnicity)
	}

	if hair, ok := portrait.character.Colour("hair"); !ok || hair.Value == [2]int{} {
		t.Errorf("the hair colour of %s is %+v, want the ethnicity's", data.ethnicity, hair)
	}

	if portrait.viewer.Look.HairColor == render.DefaultLook.HairColor {
		t.Error("the hair is drawn in the stand in colour")
	}

	application.state.picker.kind = pickCharacters
	application.pick(data.character)
	waitForHead(t, application)

	if portrait.basis.kind != basisCharacter || len(portrait.parts) <= 3 {
		t.Errorf("basis %+v drawn with %v, want %s's hair as well as the eyes, eyelashes and teeth", portrait.basis, portrait.parts, data.character)
	}

	if dump := os.Getenv("PDX_DUMP_DIR"); dump != "" {
		portrait.frameFace()
		application.Step()

		if err := writePNG(filepath.Join(dump, "portrait_lincoln.png"), portrait.viewer.Image()); err != nil {
			t.Error(err)
		}
	}

	application.closePicker(false)

	// A woman is another body and head, loaded anew with the same DNA.
	application.start(portrait.basis, portrait.character.DNA(), genes.Female)
	waitForPortrait(t, application)

	if portrait.problem != nil || !portrait.loaded() || portrait.sex != genes.Female || portrait.character.Sex != genes.Female {
		t.Fatalf("problem %v, sex %v, want a woman", portrait.problem, portrait.sex)
	}

	if portrait.basis.key != data.character {
		t.Errorf("basis = %+v after changing the sex, want it kept", portrait.basis)
	}

	// In Victoria 3 a girl is drawn with the woman's body and head, so
	// becoming one loads nothing and only the settings of the genes change;
	// the other games give a girl a body of her own, which is loaded anew.
	womanBody, womanHead := portrait.data.Assembly.Entities(genes.Female)
	girlBody, girlHead := portrait.data.Assembly.Entities(genes.Girl)
	same := womanBody == girlBody && womanHead == girlHead

	application.start(portrait.basis, portrait.character.DNA(), genes.Girl)

	if same && portrait.loading {
		t.Error("becoming a girl loads anew, though she is drawn as the woman is")
	}

	if !same {
		waitForPortrait(t, application)
	}

	if portrait.problem != nil || portrait.sex != genes.Girl || portrait.character.Sex != genes.Girl {
		t.Errorf("problem %v, sex %v; want a girl", portrait.problem, portrait.sex)
	}

	application.Step()
}

// waitForHead steps the application until the head has been read again with
// the parts its genes pick.
func waitForHead(t *testing.T, application *App) {
	t.Helper()

	deadline := time.Now().Add(time.Minute)

	for application.Step(); application.portrait.rebuilding; application.Step() {
		if time.Now().After(deadline) {
			t.Fatal("the head was not read again within a minute")
		}
	}

	application.Step()
}

// agedDecals checks that the genes lay their decals over the face of an old
// man, wrinkles and crow's feet among them, with every texture they name,
// and that they are drawn. With PDX_DUMP_DIR set, the face is written out at
// the default age and at the whole of a life, to compare with the game's portrait
// editor.
func agedDecals(t *testing.T, application *App) {
	t.Helper()

	portrait := application.portrait
	character := portrait.character
	character.reset(character.Basis)
	portrait.frameFace()

	dump := os.Getenv("PDX_DUMP_DIR")

	for _, age := range []int{characters.DefaultAge, characters.MaxAge} {
		character.Age = age
		character.changed = true
		application.Step()

		if dump == "" {
			continue
		}

		if err := writePNG(filepath.Join(dump, fmt.Sprintf("portrait_face_age_%d.png", age)), portrait.viewer.Image()); err != nil {
			t.Error(err)
		}
	}

	decals := character.decals(portrait.data.Textures)

	laid := map[string]bool{}

	for _, decal := range decals {
		if decal.Diffuse == nil && decal.Normal == nil && decal.Properties == nil {
			t.Errorf("a decal of the %s is laid without any of its textures", decal.BodyPart)
		}

		laid[decal.BodyPart] = true
	}

	if !laid["head"] || len(decals) < 5 {
		t.Fatalf("%d decals are laid at the whole of a life, over %v; want wrinkles over the head", len(decals), laid)
	}

	for _, gene := range installedOf(portrait.data.Game).aged {
		found := false

		for _, morph := range character.Morphs {
			found = found || morph.Gene.Key == gene && morph.Drawn
		}

		if !found {
			t.Errorf("%s is not drawn", gene)
		}
	}

	// The decals are drawn: the face without them is another.
	aged := portrait.viewer.Image()

	for _, uploaded := range []*render.Model{portrait.body, portrait.head} {
		if err := uploaded.LayDecals(nil, portrait.viewer.Look); err != nil {
			t.Fatal(err)
		}
	}

	application.Step()

	if dump != "" {
		if err := writePNG(filepath.Join(dump, "portrait_face_age_100_without_decals.png"), portrait.viewer.Image()); err != nil {
			t.Error(err)
		}
	}

	if changed := differingPixels(aged, portrait.viewer.Image()); changed < 100 {
		t.Errorf("the decals of an old man change %d pixels of his face, want them to show", changed)
	}

	character.Age = characters.DefaultAge
	character.changed = true
	application.Step()
}

// writePNG writes a picture out, for a person to look at.
func writePNG(path string, picture image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}

	if err := png.Encode(file, picture); err != nil {
		file.Close()

		return err
	}

	return file.Close()
}

// differingPixels counts the pixels two pictures of the same size differ in.
func differingPixels(a, b *image.RGBA) int {
	count := 0

	for index := 0; index+3 < len(a.Pix) && index+3 < len(b.Pix); index += 4 {
		if [4]uint8(a.Pix[index:index+4]) != [4]uint8(b.Pix[index:index+4]) {
			count++
		}
	}

	return count
}

// animated checks that the portrait plays idle by default, which moves it as
// time goes on once its animations are read, and that playing none stands it
// in the pose its meshes are stored in.
func animated(t *testing.T, application *App) {
	t.Helper()

	portrait := application.portrait
	playing := &portrait.animation

	if playing.chosen != defaultAnimation || playing.none {
		t.Fatalf("playing %q, none %v; want %s", playing.chosen, playing.none, defaultAnimation)
	}

	// The animation's samples are read off the thread that draws.
	deadline := time.Now().Add(30 * time.Second)

	for {
		application.Step()

		if _, _, _, ok := playing.body.Playing(); ok && len(playing.samples) > 0 && len(playing.reading) == 0 {
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("the idle animation was not read within half a minute")
		}
	}

	// An animation that changes a joint moves the portrait. A game whose idle
	// is a pose, as Europa Universalis 5 stands in bind_pose, of frames that
	// all hold the same, holds it instead.
	moving := false

	for _, samples := range playing.samples {
		if samples != nil && samples.Frames > 1 && samples.Changes() != 0 {
			moving = true
		}
	}

	before := portrait.viewer.Image()
	time.Sleep(300 * time.Millisecond)
	application.Step()

	changed := differingPixels(before, portrait.viewer.Image())

	switch {
	case moving && changed == 0:
		t.Error("the portrait stood still while idle played")
	case !moving && changed != 0:
		t.Errorf("%d pixels changed while idle held a pose", changed)
	}

	// Paused, it stands still.
	playing.paused = true
	application.Step()

	paused := portrait.viewer.Image()
	time.Sleep(100 * time.Millisecond)
	application.Step()

	if changed := differingPixels(paused, portrait.viewer.Image()); changed != 0 {
		t.Errorf("%d pixels changed while the animation was paused", changed)
	}

	playing.paused = false

	// Every set can be picked for every sex the portrait can be.
	if choices := playing.choices(portrait.sex); len(choices) == 0 || choices[0] != (animationChoice{set: defaultAnimation}) {
		t.Errorf("choices = %v, want %s first", choices, defaultAnimation)
	}

	playing.none = true
	playing.restart(portrait.sex)
	application.Step()

	if _, _, _, ok := playing.body.Playing(); ok {
		t.Error("the body plays something with no animation picked")
	}

	playing.none = false
	playing.restart(portrait.sex)
	application.Step()
}

// Images dropped onto the window open as references in windows of their own,
// a file that is no image is refused in red, and a closed window lets go of
// its picture.
func TestReferences(t *testing.T) {
	application, _ := startApp(t, "")
	defer application.Close()

	dir := t.TempDir()
	photo := filepath.Join(dir, "photo.png")
	writeImage(t, photo, 64, 48)

	application.dropFiles([]string{photo, photo, filepath.Join(dir, "notes.txt")})

	if !application.state.statusError || !strings.Contains(application.state.status, "notes.txt") {
		t.Errorf("status %q, want notes.txt refused in red", application.state.status)
	}

	deadline := time.Now().Add(10 * time.Second)
	for len(application.references.shown) < 2 && time.Now().Before(deadline) {
		application.Step()
	}

	shown := application.references.shown
	if len(shown) != 2 || shown[0].title() == shown[1].title() {
		t.Fatalf("%d references, want the picture twice in windows of their own", len(shown))
	}

	application.Step()

	if _, ok := gui.FindWindow(shown[0].title()); !ok {
		t.Errorf("no window %q", shown[0].title())
	}

	// Escape closes the reference that was touched last, and it is let go of
	// a frame later.
	application.state.focusedWindow = shown[1].title()
	application.closeFocusedWindow()
	application.Step()
	application.Step()

	if len(application.references.shown) != 1 || application.references.shown[0] != shown[0] {
		t.Errorf("after closing one, %d references are left", len(application.references.shown))
	}

	// View > Open Reference asks for an image and opens it as a dropped one
	// is opened, and the next time asks in the same folder.
	dialogs := &fakeDialogs{answers: []string{photo}}
	application.dialogs = dialogs

	application.openReference()
	answerDialog(t, application)

	for len(application.references.shown) < 2 && time.Now().Before(deadline) {
		application.Step()
	}

	if len(application.references.shown) != 2 {
		t.Errorf("%d references after opening one, want 2", len(application.references.shown))
	}

	if asked := dialogs.lastAsked(); asked.save || len(asked.filter.patterns) != len(referenceExtensions) {
		t.Errorf("the dialog asked %+v, want an image to open", asked)
	}

	application.openReference()
	answerDialog(t, application)

	if asked := dialogs.lastAsked(); filepath.Clean(asked.start) != dir {
		t.Errorf("the second dialog opens at %q, want %q", asked.start, dir)
	}
}

// animationProps are the variants of idle each game's installed-game test
// plays, each holding one prop: the entity it holds, where the game says it,
// and the joint it is hung from, or the start of its name. Europa Universalis
// 5's animations hold no props.
var animationProps = map[game.Game][]struct{ variant, entity, joint string }{
	game.Victoria3: {
		{"saber_pop_idle", "prop_saber_entity", "bn_l_prop"},
		{"smoker_character_idle", "", "bn_h_mouth_"},
	},
	game.CrusaderKings3: {
		{"imprisoned_house_arrest", "shackles_arrest_01_entity", "bn_r_prop"},
		// Crusader Kings 3 gives this sword from the pack one_handed_sword,
		// the last block of it, which every character can hold.
		{"character_robert", "portrait_prop_western_sword_02_entity", "bn_r_prop"},
	},
}

// An animation variant that holds a prop has it hung from its joint, such as
// a sabre from the hand and a pipe from the lips, and the default of the set
// lets go of it again. Where the game has a props gene, as Victoria 3 does, a
// prop it picks is held beside the animation's. Where a set is dressed beside
// its default, as Crusader Kings 3's chancellor is, the default holds that, and
// so does a variant that is not dressed itself.
func TestAnimationProps(t *testing.T) {
	folder := os.Getenv("PDX_GAME_DIR")
	if folder == "" {
		t.Skip("set PDX_GAME_DIR to the game folder to run this test")
	}

	application, _ := startApp(t, fmt.Sprintf(`{"Folders":[{"Name":"game","Path":%q}],"InterfaceScale":1}`, folder))
	defer application.Close()

	waitForPortrait(t, application)
	application.state.welcome = false

	p := application.portrait
	playing := &p.animation

	cases := animationProps[p.data.Game]
	if len(cases) == 0 {
		t.Skipf("%v's animations hold no props", p.data.Game)
	}

	settle := func() {
		t.Helper()

		deadline := time.Now().Add(30 * time.Second)
		for time.Now().Before(deadline) {
			application.Step()

			if !p.rebuilding && !p.character.partsChanged && len(p.missingProps()) == 0 && len(p.props) == len(p.wantedProps) {
				return
			}
		}

		t.Fatal("the props were not read in time")
	}

	for _, test := range cases {
		playing.chosen, playing.variant = "idle", test.variant
		playing.restart(p.sex)
		settle()

		if len(p.props) != 1 {
			t.Fatalf("%s holds %d props, want 1", test.variant, len(p.props))
		}

		prop := p.props[0]
		if (test.entity != "" && prop.Entity != test.entity) || !strings.HasPrefix(prop.Joint, test.joint) || !prop.model.Hanging() {
			t.Errorf("%s holds %s from %s, hanging %v; want %s from %s", test.variant, prop.Entity, prop.Joint, prop.model.Hanging(), test.entity, test.joint)
		}

		if models := p.models(); len(models) != 3 || models[2] != prop.model {
			t.Errorf("%s: the portrait is drawn with %d models, want the prop among them", test.variant, len(models))
		}
	}

	playing.variant = ""
	playing.restart(p.sex)
	settle()

	if len(p.props) != 0 || len(p.models()) != 2 {
		t.Errorf("the default of idle holds %d props", len(p.props))
	}

	if p.data.Game == game.CrusaderKings3 {
		for _, variant := range []string{"", "idle"} {
			playing.chosen, playing.variant = "chancellor", variant
			playing.restart(p.sex)
			settle()

			if len(p.props) != 1 || p.props[0].Entity != "portrait_prop_western_scroll_01_entity" {
				t.Errorf("chancellor %q holds %+v, want the scroll written beside its default", variant, p.props)
			}
		}

		playing.chosen, playing.variant = "idle", ""
		playing.restart(p.sex)
		settle()
	}

	// The props gene is listed, and a cane picked in it is held from the
	// right hand.
	var prop *characters.Accessory
	for index := range p.character.Accessories {
		if p.character.Accessories[index].Gene.Key == "props" {
			prop = &p.character.Accessories[index]
		}
	}

	if p.data.Game != game.Victoria3 {
		if prop != nil {
			t.Errorf("%v has a props gene, which only Victoria 3 is known to have", p.data.Game)
		}

		return
	}

	if prop == nil || prop.Hidden || categories[prop.Category].id != "props" {
		t.Fatalf("the props gene is %+v, want it listed under Props", prop)
	}

	prop.Template = slices.IndexFunc(prop.Templates, func(template genes.AccessoryTemplate) bool { return template.Name == "gene_walkingcane_01" })
	prop.Value = 255
	p.character.partsChanged = true
	settle()

	if len(p.props) != 1 || p.props[0].Entity != "prop_walkingcane_entity" || p.props[0].Joint != "bn_r_prop" {
		t.Errorf("a cane picked holds %+v, want the cane from the right hand", p.props)
	}

	// An animation's prop is held beside the one the DNA picks, as the game
	// holds them.
	playing.variant = cases[0].variant
	playing.restart(p.sex)
	settle()

	held := []string{}
	for _, hung := range p.props {
		held = append(held, hung.Entity)
	}

	slices.Sort(held)

	if !slices.Equal(held, []string{cases[0].entity, "prop_walkingcane_entity"}) || len(p.models()) != 4 {
		t.Errorf("with %s played and a cane picked, the portrait holds %v, want both", cases[0].variant, held)
	}
}

// waitForRebuild steps the application until the head and the body are no
// longer being read again.
func waitForRebuild(t *testing.T, application *App) {
	t.Helper()

	deadline := time.Now().Add(time.Minute)

	for range 3 {
		application.Step()
	}

	for application.portrait.rebuilding {
		if time.Now().After(deadline) {
			t.Fatal("the portrait was not read again within a minute")
		}

		application.Step()
	}

	application.Step()
}

// With the game configured, the looks of its clothes dress the portrait: with
// nothing picked of them, none of its clothes; with the game's fallback
// picked, its clothes, where it has any; with another look, other clothes than
// the fallback's. The body is
// read again with them, posed with it, and the picture changes. It is skipped
// unless PDX_GAME_DIR points at the game.
func TestLooksDressThePortrait(t *testing.T) {
	folder := os.Getenv("PDX_GAME_DIR")
	if folder == "" {
		t.Skip("set PDX_GAME_DIR to the game folder to run this test")
	}

	application, _ := startApp(t, fmt.Sprintf(`{"Folders":[{"Name":"game","Path":%q}],"InterfaceScale":1}`, folder))
	defer application.Close()

	waitForPortrait(t, application)
	application.state.welcome = false

	portrait := application.portrait
	portrait.figure = true
	portrait.frameFigure()
	waitForRebuild(t, application)

	bare := portrait.viewer.Image()

	// Dressing is a later step of making a character, and off to begin with.
	if portrait.character.Looks.Dressed || len(portrait.bodyParts) > 0 {
		t.Errorf("before it is turned on, the portrait is dressed in %v", portrait.bodyParts)
	}

	// Victoria 3 and Europa Universalis 5 give their clothes a fallback;
	// Crusader Kings 3's clothes are those of its ruler designer, a single
	// look without one.
	clothes, ok := portrait.data.Modifiers.Get("clothes")
	if !ok {
		t.Fatal("the game has no clothes")
	}

	if clothes.Fallback == "" && portrait.data.Game != game.CrusaderKings3 {
		t.Errorf("%v's clothes have no fallback", portrait.data.Game)
	}

	dress := func(look string) {
		portrait.character.Looks.Dressed = true
		portrait.character.Looks.Pick("clothes", look)
		portrait.character.redress()
		waitForRebuild(t, application)
	}

	dress("")

	// Crusader Kings 3 dresses the legs by a group of their own, legwear,
	// which the looks dress in whatever the clothes are.
	undressed := slices.Clone(portrait.bodyParts)
	if len(undressed) > 0 && portrait.data.Game != game.CrusaderKings3 {
		t.Errorf("with no clothes picked, the body is drawn with %v", undressed)
	}

	// Victoria 3's fallback dresses a character in its default clothes;
	// Europa Universalis 5's is no clothes at all, its template no_clothes,
	// which draws none. Other clothes than the undressed portrait's are
	// looked for where there is no fallback.
	fallback := undressed

	if clothes.Fallback != "" {
		dress(clothes.Fallback)
		fallback = slices.Clone(portrait.bodyParts)

		if len(fallback) > 0 {
			if changed := differingPixels(bare, portrait.viewer.Image()); changed < 1000 {
				t.Errorf("in the fallback %s, %d pixels changed", clothes.Fallback, changed)
			}
		}
	}

	// Some look of the first few puts on other clothes than the fallback.
	tried := 0

	for _, modifier := range clothes.Modifiers {
		if modifier.Name == clothes.Fallback || len(modifier.Genes) == 0 {
			continue
		}

		dress(modifier.Name)

		if len(portrait.bodyParts) > 0 && !slices.Equal(portrait.bodyParts, fallback) {
			return
		}

		if tried++; tried == 10 {
			break
		}
	}

	t.Errorf("none of %d looks of the clothes drew other clothes than the fallback's %v", tried, fallback)
}

// With a game whose portrait modifiers lay the decals of a wound, as the
// special_decals of Victoria 3's newer files do, dressing the portrait in one
// lays its decal over the face: the special gene the modifier adds, at a
// value of 0, lays its decal wholly, and the picture changes. It is skipped
// unless PDX_GAME_DIR points at such a game.
func TestLooksLayAWound(t *testing.T) {
	game := os.Getenv("PDX_GAME_DIR")
	if game == "" {
		t.Skip("set PDX_GAME_DIR to the game folder to run this test")
	}

	application, _ := startApp(t, fmt.Sprintf(`{"Folders":[{"Name":"game","Path":%q}],"InterfaceScale":1}`, game))
	defer application.Close()

	waitForPortrait(t, application)
	application.state.welcome = false

	portrait := application.portrait

	decals, ok := portrait.character.Looks.Group("special_decals")
	if !ok {
		t.Skip("the game's portrait modifiers lay no decals")
	}

	wound := ""
	for _, modifier := range decals.Modifiers {
		if modifier.Name != decals.Fallback && len(modifier.Genes) > 0 {
			wound = modifier.Name

			break
		}
	}

	waitForRebuild(t, application)
	bare := portrait.viewer.Image()

	laid := len(portrait.character.decals(portrait.data.Textures))

	portrait.character.Looks.Dressed = true
	portrait.character.Looks.Pick("special_decals", wound)
	portrait.character.redress()
	waitForRebuild(t, application)

	if got := len(portrait.character.decals(portrait.data.Textures)); got <= laid {
		t.Errorf("dressed in %s, %d decals are laid, want more than the %d of the DNA", wound, got, laid)
	}

	// The decals the modifier adds are laid after the DNA's own, with the
	// textures they name.
	for _, decal := range portrait.character.decals(portrait.data.Textures)[laid:] {
		if decal.Diffuse == nil {
			t.Errorf("a decal of %s is laid without its texture", wound)
		}
	}

	if changed := differingPixels(bare, portrait.viewer.Image()); changed < 200 {
		t.Errorf("dressed in %s, %d pixels changed", wound, changed)
	}

	if dir := os.Getenv("PDX_SHOTS_DIR"); dir != "" {
		if err := writePNG(filepath.Join(dir, "wound.png"), portrait.viewer.Image()); err != nil {
			t.Error(err)
		}
	}
}

// With the game configured, a range an element of the clothes gives one of
// the special accessory genes over the whole of it, as Bhagat Singh's clothes
// give Victoria 3's shirt and legwear, picks among every accessory of the
// template, which the Portrait Modifiers window lists to pick one of. It is
// skipped unless PDX_GAME_DIR points at a game with such a range of a
// template of several accessories: Europa Universalis 5's hold one each.
func TestRangesOfSpecialGenesPick(t *testing.T) {
	game := os.Getenv("PDX_GAME_DIR")
	if game == "" {
		t.Skip("set PDX_GAME_DIR to the game folder to run this test")
	}

	application, _ := startApp(t, fmt.Sprintf(`{"Folders":[{"Name":"game","Path":%q}],"InterfaceScale":1}`, game))
	defer application.Close()

	waitForPortrait(t, application)

	portrait := application.portrait

	clothes, ok := portrait.character.Looks.Group("clothes")
	if !ok {
		t.Skip("the game has no clothes")
	}

	checked := 0

	for _, element := range clothes.Modifiers {
		for _, change := range element.Genes {
			_, special := portrait.data.Genes.SpecialAccessoryGenes.Get(change.Gene)
			if !special || change.Range != database.Some(genes.Range{Min: 0, Max: 1}) {
				continue
			}

			template, picks := rangePicks(portrait.data.Genes, change, genes.Male)
			if template == nil {
				t.Errorf("%s: the %s template %s is not found", element.Name, change.Gene, change.Template)

				continue
			}

			weighted := 0
			for _, choice := range template.For(genes.Male).Choices {
				if choice.Weight > 0 {
					weighted++
				}
			}

			if weighted < 2 {
				continue
			}

			checked++

			if len(picks) != weighted {
				t.Errorf("%s: the range of %s %s picks %d of its %d accessories", element.Name, change.Gene, change.Template, len(picks), weighted)
			}
		}
	}

	if checked == 0 {
		t.Skip("the game's clothes give no special accessory gene of several accessories a whole range")
	}
}

// A portrait drawn too slowly is warned of in the status bar, which names the
// graphics chip the window draws with.
func TestSlowGraphicsAreWarnedOf(t *testing.T) {
	application, _ := startApp(t, "")
	defer application.Close()

	if application.graphics == "" || application.graphics == "an unknown graphics chip" {
		t.Errorf("the graphics chip is %q, want the driver's name for it", application.graphics)
	}

	application.state.frameRate.slow, application.state.frameRate.rate = true, 4

	for range 3 {
		application.Step()
	}

	if label := application.slowWarning(); !strings.Contains(label, "Slow graphics") {
		t.Errorf("a slow portrait is warned of as %q", label)
	}
}
