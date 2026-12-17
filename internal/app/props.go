package app

import (
	"fmt"
	"slices"

	"github.com/kaiser-chris/pdx-asset-go/model"
	"github.com/kaiser-chris/pdx-asset-go/render"
	characters "github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/report"
)

// An animation variant can give the portrait props to hold, such as a sabre
// or a pipe, through the portrait modifiers it names; which ones
// pdx-parser-go's character.PropParts works out. A prop that hangs from a
// joint is a model of its own, which moves with the joint; one posed with the
// head is a part of it, as the hair is.

// hungProp is a prop hung from a joint, uploaded.
type hungProp struct {
	characters.Prop
	model *render.Model
}

// loadedProp is a prop read off the thread that draws, to upload.
type loadedProp struct {
	characters.Prop
	model *model.Model
}

// wantProps works out the props of what the portrait plays, when that has
// changed, and has rebuildHead draw them with those of the DNA: the head
// read again with those posed with it, and those hung from joints read.
func (p *portrait) wantProps() {
	key := p.animation.key(p.sex)
	if key == p.propsFor {
		return
	}

	p.propsFor = key

	played, diagnostics := characters.PropParts(p.data.Modifiers, p.data.Genes, p.data.Accessories, p.animation.modifiers(p.sex), p.sex)
	p.diagnostics = append(p.diagnostics, diagnostics...)

	p.played = played
	p.character.partsChanged = true
}

// missingProps are the props hung from joints that are wanted and not hung
// yet.
func (p *portrait) missingProps() []characters.Prop {
	var missing []characters.Prop

	for _, wanted := range p.wantedProps {
		if !slices.ContainsFunc(p.props, func(hung hungProp) bool { return hung.Prop == wanted }) {
			missing = append(missing, wanted)
		}
	}

	return missing
}

// takeProps uploads the props read, lets go of those no longer wanted, and
// hangs every prop from its joint, on the body or on the head, whichever has
// it.
func (p *portrait) takeProps(loaded []loadedProp) {
	for _, prop := range loaded {
		if !slices.Contains(p.wantedProps, prop.Prop) {
			continue
		}

		uploaded, err := p.renderer.Upload(prop.model)
		if err != nil {
			warn(err)

			continue
		}

		p.props = append(p.props, hungProp{Prop: prop.Prop, model: uploaded})
	}

	p.props = slices.DeleteFunc(p.props, func(hung hungProp) bool {
		if slices.Contains(p.wantedProps, hung.Prop) {
			return false
		}

		hung.model.Unload()

		return true
	})

	p.hangProps()
}

// hangProps hangs the props from their joints, which the head has to be
// done again for when it is read again.
func (p *portrait) hangProps() {
	for _, prop := range p.props {
		parent := p.body
		if _, _, ok := p.body.JointPosition(prop.Joint); !ok {
			parent = p.head
		}

		prop.model.Hang(parent, prop.Joint)

		if !prop.model.Hanging() {
			p.diagnostics = append(p.diagnostics, report.Diagnostic{
				Severity: report.SeverityWarning,
				Subject:  "entity " + prop.Entity,
				Message:  fmt.Sprintf("neither the body nor the head has the joint %s it hangs from; drawn where its mesh puts it", prop.Joint),
			})
		}
	}
}

// unloadProps lets go of every prop.
func (p *portrait) unloadProps() {
	for _, prop := range p.props {
		prop.model.Unload()
	}

	p.props, p.wantedProps, p.played, p.propsFor = nil, nil, characters.Parts{}, ""
}

// models are the models the portrait is drawn with: the body, the head and
// the props.
func (p *portrait) models() []*render.Model {
	drawn := []*render.Model{p.body, p.head}

	for _, prop := range p.props {
		drawn = append(drawn, prop.model)
	}

	return drawn
}
