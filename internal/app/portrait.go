package app

import (
	"image"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/kaiser-chris/pdx-asset-go/model"
	portraits "github.com/kaiser-chris/pdx-asset-go/portrait"
	"github.com/kaiser-chris/pdx-asset-go/studio"
	"github.com/kaiser-chris/pdx-asset-go/texture"
	characters "github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/report"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/config"
)

// portrait is what the portrait panel shows: pdx-asset-go's studio, which
// draws the portrait, with the character whose DNA it is drawn from, and the
// loading that produces all of it.
type portrait struct {
	*studio.Studio

	// characterFolder is the folder below a game or mod folder its characters
	// are kept in, common/dna_data or, in Europa Universalis 5,
	// common/persistent_dna, whose DNA is written with a priority; see
	// pdx-parser-go's character.CharacterFolder. swatches are the palettes as
	// pixels for the interface.
	characterFolder string
	swatches        map[string]*image.RGBA

	// character is the DNA the portrait is drawn from, and basis what it
	// started from.
	character *character
	basis     basis

	// rebuilding is set while the head or the body is read again with other
	// parts, or props are read, which heads brings back.
	rebuilding bool
	heads      chan dressedResult

	// highlight is what the portrait highlights; see highlight.go.
	highlight highlighting

	// loading is set while a load runs, and generation counts the loads
	// started, so that a load the folders have changed under since is
	// dropped rather than shown.
	loading    bool
	generation int
	results    chan portraitResult

	// problem is why the portrait could not be loaded or uploaded, and
	// diagnostics what was reported while loading it.
	problem     error
	diagnostics report.Diagnostics

	// width and height are the size the panel had to show the picture in,
	// which the next frame draws it at.
	width, height int32
}

// basis is what a character started from: nothing but the template
// ethnicity, an ethnicity, a character of the game, or a DNA from the
// clipboard or that the application was started with.
type basis struct {
	kind basisKind

	// key is the ethnicity's or the character's, and ethnicity the
	// ethnicity, flattened, whose colours the colour pickers outline: the
	// template ethnicity's for a portrait started from scratch.
	key       string
	ethnicity *genes.Ethnicity

	// identifier is the key the portrait's DNA is saved under, which the
	// user can change: a character's own to start with, nothing for an
	// ethnicity or scratch. file is where the DNA is kept, the file a
	// character's was read from or the one it was saved to since, nil for a
	// DNA that is in no file yet; see saving.go.
	identifier string
	file       *dnaFile
}

type basisKind int

const (
	basisScratch basisKind = iota
	basisEthnicity
	basisCharacter
	basisClipboard
	basisOpened
)

// describe is what the portrait shows of a basis: what it is and the key the
// game defines it under. The game files give a character or an ethnicity no
// name of its own, so it is not made one up.
func (b basis) describe() string {
	switch b.kind {
	case basisEthnicity:
		return "Ethnicity " + b.key
	case basisCharacter:
		return b.key
	case basisClipboard:
		if b.key == "" {
			return "a DNA string from the clipboard"
		}

		return b.key + " from the clipboard"
	case basisOpened:
		if b.key == "" {
			return "a DNA string"
		}

		return b.key
	default:
		return "Scratch"
	}
}

// portraitResult is what a load comes back with.
type portraitResult struct {
	generation int
	sex        genes.Sex
	dna        *genes.DNA
	basis      basis

	data            *portraits.Data
	body, head      *model.Model
	parts           []string
	tags            []string
	characterFolder string
	swatches        map[string]*image.RGBA
	diagnostics     report.Diagnostics
	err             error
}

// dressedResult is what reading the head or the body again with other parts
// comes back with.
type dressedResult struct {
	generation int
	dressed    *studio.Dressed
}

// newPortrait prepares the studio. It needs the OpenGL context.
func newPortrait() (*portrait, error) {
	drawn, err := studio.New()
	if err != nil {
		return nil, err
	}

	return &portrait{Studio: drawn, results: make(chan portraitResult, 1), heads: make(chan dressedResult, 1)}, nil
}

// load starts reading the portrait of a sex from the configured folders on a
// goroutine of its own: reading the asset files and the genes and decoding
// the textures takes long enough that the window would stop answering
// meanwhile. The portrait is drawn from a DNA once it is loaded, and from the
// template ethnicity for no DNA.
func (p *portrait) load(configured []config.Folder, sex genes.Sex, dna *genes.DNA, from basis) {
	p.generation++
	p.loading = true
	p.problem = nil

	generation := p.generation

	sources := make([]folders.Source, 0, len(configured))
	for _, folder := range configured {
		sources = append(sources, folders.Source{Name: folder.Name, Path: folder.Path})
	}

	go func() {
		result := readPortrait(folders.Open(sources), sex, dna, from)
		result.generation = generation

		send(p.results, result)
	}()
}

// send hands a result over without blocking: one nobody waits for any more is
// replaced rather than left blocking the goroutine.
func send[T any](results chan T, result T) {
	select {
	case results <- result:
	default:
		select {
		case <-results:
		default:
		}
		results <- result
	}
}

// readPortrait reads everything a portrait is made from, the body and the
// head of a sex, the head seated on the body and drawn with the parts the
// DNA picks, the template ethnicity's for none. It is plain Go, which runs
// off the thread that draws.
func readPortrait(set *folders.Set, sex genes.Sex, dna *genes.DNA, from basis) portraitResult {
	data := portraits.Read(set)
	result := portraitResult{sex: sex, basis: from, data: data, diagnostics: data.Diagnostics}

	body, diagnostics, err := data.Body(sex, nil)
	if err != nil {
		return portraitResult{err: err}
	}

	result.body = body
	result.diagnostics = append(result.diagnostics, diagnostics...)
	result.characterFolder = characters.CharacterFolder(data.Game).Path

	// A portrait started from scratch is the template ethnicity, every
	// gene neutral, as the game's portrait editor shows it.
	if result.basis.kind == basisScratch {
		neutral, ethnicity, diagnostics := data.Scratch()
		result.diagnostics = append(result.diagnostics, diagnostics...)
		result.basis.key, result.basis.ethnicity = portraits.TemplateEthnicity, ethnicity

		if dna == nil {
			dna = neutral
		}
	}

	if dna == nil {
		dna = data.Genes.Preview(result.basis.ethnicity, genes.PreviewNeutral)
	}

	result.dna = dna

	result.swatches = map[string]*image.RGBA{}
	for what, palette := range data.Palettes {
		result.swatches[what] = swatchOf(palette)
	}

	result.diagnostics = append(result.diagnostics, studio.BlendProblems(data.Genes)...)

	// The props hung from joints are read once the portrait plays, with
	// those of its animation, and the looks it is dressed in once it is
	// drawn; see dress and looksui.go.
	drawn, diagnostics := characters.DrawnParts(data.Genes, data.Accessories, data.Genes.ApplyModifiers(dna, sex), sex)
	result.diagnostics = append(result.diagnostics, diagnostics...)
	result.tags = drawn.Tags

	head, diagnostics, err := data.Head(sex, body, drawn.Head)
	if err != nil {
		return portraitResult{err: err}
	}

	result.diagnostics = append(result.diagnostics, diagnostics...)
	result.head, result.parts = head, drawn.Head

	return result
}

// swatchOf is a palette as pixels the interface can show, worked out from
// its blocks where it is compressed.
func swatchOf(palette *texture.Image) *image.RGBA {
	swatch := image.NewRGBA(image.Rect(0, 0, palette.Width, palette.Height))

	for y := range palette.Height {
		for x := range palette.Width {
			colour, _ := palette.Colour(x, y)
			copy(swatch.Pix[swatch.PixOffset(x, y):], colour[:])
		}
	}

	return swatch
}

// poll picks up a finished load, or a head read again, and uploads its
// models. It reports whether a load finished, and runs on the goroutine that
// owns the OpenGL context.
func (p *portrait) poll() bool {
	p.pollDressed()

	select {
	case result := <-p.results:
		if result.generation != p.generation {
			return false
		}

		p.loading = false
		p.diagnostics = result.diagnostics
		p.problem = result.err

		if result.err != nil {
			p.unloadModels()

			return true
		}

		// The body is dressed in its clothes once the character is drawn.
		figure := portraits.Figure{Body: result.body, Head: result.head, Parts: characters.Parts{Head: result.parts}}
		if err := p.Load(result.data, result.sex, figure); err != nil {
			p.problem = err

			return true
		}

		p.characterFolder, p.swatches = result.characterFolder, result.swatches
		p.basis = result.basis

		age := characters.DefaultAge
		if p.character != nil {
			age = p.character.Age
		}

		if given, ok := result.dna.Age.Get(); ok {
			age = characters.AgeOf(given)
		}

		// The looks picked stay picked through another sex or another start,
		// and the new body is dressed in them as soon as it is drawn.
		var kept characters.Looks
		if p.character != nil {
			kept = p.character.Looks
			kept.Trying = characters.Pick{}
		}

		kept.Groups = characters.GroupsOf(result.data.Modifiers)

		p.character = newCharacter(result.data.Genes, result.sex, result.dna, p.Attributes())
		p.character.Age = age
		p.character.Looks = kept
		p.character.Tags = result.tags
		p.character.partsChanged = p.character.Looks.Dressed

		p.highlight.forget()

		return true

	default:
		return false
	}
}

// pollDressed picks up a head or a body read again with other parts, and
// draws it in the place of the one drawn.
func (p *portrait) pollDressed() {
	select {
	case result := <-p.heads:
		p.rebuilding = false

		if result.generation != p.generation || !p.loaded() {
			return
		}

		took, diagnostics, err := p.Take(result.dressed)
		p.diagnostics = append(p.diagnostics, diagnostics...)

		if err != nil {
			warn(err)

			return
		}

		// Another body may be morphed by other attributes, and its colours
		// and decals are laid anew; so are those of another head.
		if took.Body {
			p.character.SetDrawable(p.Attributes())
			p.character.coloursChanged = true
		}

		if took.Body || took.Head {
			p.character.changed = true
			p.highlight.forget()
		}

	default:
	}
}

// dress reads the head again on a goroutine of its own when the accessory
// genes, or the looks the character is dressed in, pick other parts for it
// than it is drawn with, the body again when they dress it in other clothes,
// and the props of what it plays. While they are being read, another change
// waits for them.
func (p *portrait) dress() {
	if p.rebuilding || (!p.character.partsChanged && !p.PlayChanged()) {
		return
	}

	p.character.partsChanged = false

	reading, retagged, diagnostics := p.Dress(p.character.Character)
	p.diagnostics = append(p.diagnostics, diagnostics...)

	// Other tags set other settings of the genes, such as the shrinking of
	// the legs under trousers.
	if retagged {
		p.character.changed = true
	}

	if reading == nil {
		return
	}

	p.rebuilding = true
	generation := p.generation

	go func() {
		send(p.heads, dressedResult{generation: generation, dressed: reading.Read()})
	}()
}

// loaded reports whether there is a portrait to show.
func (p *portrait) loaded() bool {
	return p.Loaded() && p.character != nil
}

// draw morphs the models by the genes if they changed, poses them, highlights
// what is pointed at, and draws the models into the viewer's picture, at the
// size the panel last had for it. It runs before the interface, while raylib
// drawing is active.
func (p *portrait) draw() {
	if p.width > 0 && p.height > 0 {
		p.Viewer.Resize(p.width, p.height)
	}

	if !p.loaded() {
		p.Draw()

		return
	}

	p.dress()

	// The morph genes and the age shift the colours as well.
	if p.character.coloursChanged || p.character.changed {
		p.Colour(p.character.Character)
		p.character.coloursChanged = false

		// The skin colour is blended into the decals as they are laid.
		p.character.changed = true
	}

	if p.character.changed {
		p.Morph(p.character.Character)
		p.character.changed = false
	}

	p.Pose(float64(rl.GetFrameTime()))
	p.highlight.update(p)
	p.Draw()

	for _, problem := range p.Problems() {
		warn(problem)
	}
}

// unloadModels lets go of the portrait drawn and the character drawn as.
func (p *portrait) unloadModels() {
	p.Clear()
	p.character = nil
	p.highlight.forget()
}

// start draws the portrait from a DNA of a sex: the character's genes are set
// as the DNA has them, and the head drawn with the parts it picks. Another
// sex is another body and head, which are loaded anew.
func (a *App) start(from basis, dna *genes.DNA, sex genes.Sex) {
	p := a.portrait
	if p == nil {
		return
	}

	// Where a boy and a man, or a girl and a woman, share their body and
	// head, as in Victoria 3, only the settings of the genes change between
	// them.
	body, _ := p.Data.Assembly.Entities(sex)
	loaded, _ := p.Data.Assembly.Entities(p.Sex)

	if !p.loaded() || body != loaded {
		p.load(a.settings.Folders, sex, dna, from)
		a.setStatus("Loading the portrait")

		return
	}

	p.basis = from
	p.Sex, p.character.Sex = sex, sex
	p.character.reset(dna)
	p.Animation.Restart(sex)
	p.Framing = true

	if age, ok := dna.Age.Get(); ok {
		p.character.Age = characters.AgeOf(age)
	}

	p.highlight.forget()
}

// startPortrait loads the portrait from the folders in the settings, from
// scratch, or says what is missing.
func (a *App) startPortrait() {
	if a.portrait == nil {
		return
	}

	if !a.hasFolders() {
		a.portrait.unloadModels()
		a.portrait.problem = nil

		return
	}

	a.portrait.load(a.settings.Folders, genes.Male, nil, basis{})
	a.setStatus("Loading the portrait")
}

// pollPortrait picks up a finished load and reports it in the status bar.
func (a *App) pollPortrait() {
	if a.portrait == nil || !a.portrait.poll() {
		return
	}

	switch {
	case a.portrait.problem != nil:
		warn(a.portrait.problem)
		a.setStatus("The portrait could not be loaded")

		// The character asked for waits for folders that can be read, which
		// the welcome screen says how to get.
		if a.opening != nil {
			a.state.welcome = true
		}
	case len(a.portrait.diagnostics) > 0:
		a.setStatus("Loaded the portrait, with %d problems", len(a.portrait.diagnostics))
	default:
		a.setStatus("Loaded the portrait")
	}

	a.openRequested()
}

// hasFolders reports whether any game or mod folder is configured.
func (a *App) hasFolders() bool {
	return len(a.settings.Folders) > 0
}
