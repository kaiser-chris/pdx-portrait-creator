package app

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	characters "github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// The application can be started with a character to open: a file, or a DNA
// string as it is. A file holds a DNA in any of the ways the clipboard is
// read for one, or is the working file pdx-portrait keeps a character in, the
// tool a language model makes portraits with, so that what it made can be
// refined here by hand.

// Opening is the character the application is started with.
type Opening struct {
	// name is what the character is called: the name of the file without its
	// extension, or nothing for a DNA string.
	name string

	// text is what the file holds, or the DNA string.
	text string

	// sex and age are what the command line says of the character, which
	// wins over what the file says: an empty sex and an age below zero say
	// nothing.
	sex string
	age int
}

// ErrUsage is returned for a command line that is not understood, or that
// asks for help, once what is wrong with it has been written out.
var ErrUsage = errors.New("the command line is not understood")

// ParseArguments reads the command line, and the file it names. It returns
// nil where there is no character to open.
func ParseArguments(arguments []string, output io.Writer) (*Opening, error) {
	flags := flag.NewFlagSet("pdx-portrait-creator", flag.ContinueOnError)
	flags.SetOutput(output)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(output, "usage: pdx-portrait-creator [--sex <sex>] [--age <years>] [<file> | <DNA string>]")
		_, _ = fmt.Fprintln(output, "\nThe file is a working file of pdx-portrait, or holds a DNA definition, persistent DNA or a DNA string.")
		flags.PrintDefaults()
	}

	sex := flags.String("sex", "", "male, female, boy or girl, for a DNA that does not say")
	age := flags.Int("age", -1, "the age in years, for a DNA that does not say")

	if err := flags.Parse(arguments); err != nil {
		return nil, ErrUsage
	}

	if _, ok := sexNamed(*sex); *sex != "" && !ok {
		_, _ = fmt.Fprintf(output, "the sex %q is none of male, female, boy and girl\n", *sex)

		return nil, ErrUsage
	}

	if flags.NArg() > 1 {
		flags.Usage()

		return nil, ErrUsage
	}

	if flags.NArg() == 0 {
		return nil, nil
	}

	opening := &Opening{sex: *sex, age: *age}
	argument := flags.Arg(0)

	info, err := os.Stat(argument)

	switch {
	case err == nil && info.Size() > maxPasted:
		return nil, fmt.Errorf("%s is too large to be a character", argument)

	case err == nil:
		data, err := os.ReadFile(argument)
		if err != nil {
			return nil, err
		}

		base := filepath.Base(argument)
		opening.name = strings.TrimSuffix(base, filepath.Ext(base))
		opening.text = string(data)

	// A DNA string is far longer than any name, has no extension, and can
	// be longer than a path may be, which some systems report as an error of
	// its own. So only a name that looks like a file's is taken for a file
	// that is missing.
	case errors.Is(err, fs.ErrNotExist) && filepath.Ext(argument) != "":
		return nil, fmt.Errorf("%s is not there", argument)

	default:
		opening.text = argument
	}

	return opening, nil
}

// workingFormat is the newest version of pdx-portrait's working file that is
// read.
const workingFormat = 1

// workingFile is what is read of pdx-portrait's working file. A gene is
// written ["template", value], or [x, y] for a place in a palette.
type workingFile struct {
	Format int                           `json:"format"`
	Game   string                        `json:"game"`
	Sex    string                        `json:"sex"`
	Age    *int                          `json:"age"`
	Genes  map[string][2]json.RawMessage `json:"genes"`
	Looks  map[string]string             `json:"looks"`
}

// opened is a character read from what the application was started with.
type opened struct {
	// identifier is what its DNA is saved under, when anything says.
	identifier string
	dna        *genes.DNA
	sex        genes.Sex

	// age is in years, or below zero where nothing says: the DNA may then
	// still give it its own way.
	age int

	// looks are the portrait modifiers picked of each group.
	looks map[string]string
}

// read reads the character, for the game the folders are of.
func (o *Opening) read(all *genes.Genes, gameName string) (opened, error) {
	text := strings.TrimSpace(strings.TrimPrefix(o.text, "\uFEFF"))

	var (
		found opened
		err   error
	)

	if strings.HasPrefix(text, "{") {
		found, err = readWorkingFile(text, gameName)
	} else {
		dna := readPasted(text, all)

		switch {
		case dna.why != "":
			err = errors.New(dna.why)
		case !dna.usable():
			err = errors.New("it holds no DNA")
		default:
			found = opened{identifier: dna.key, dna: dna.dna, sex: sexOf(dna.dna.Sex, genes.Male), age: -1}
		}
	}

	if err != nil {
		return opened{}, err
	}

	if found.identifier == "" && script.IsKey(o.name) {
		found.identifier = o.name
	}

	found.sex = sexOf(o.sex, found.sex)

	if o.age >= 0 {
		found.age = min(o.age, characters.MaxAge)
	}

	return found, nil
}

// readWorkingFile reads pdx-portrait's working file. A gene the game does
// not have is left out as it is of any DNA, but a file made for another game
// is refused: next to nothing of it would be left.
func readWorkingFile(text, gameName string) (opened, error) {
	var file workingFile

	if err := json.Unmarshal([]byte(text), &file); err != nil {
		return opened{}, fmt.Errorf("it is not a working file of pdx-portrait: %w", err)
	}

	switch {
	case file.Format > workingFormat:
		return opened{}, fmt.Errorf("it was written by a newer pdx-portrait, in format %d: update %s", file.Format, applicationName)
	case len(file.Genes) == 0:
		return opened{}, errors.New("it gives no genes")
	case file.Game != "" && file.Game != gameName:
		return opened{}, fmt.Errorf("it was made for %s, and the folders in Settings are of %s", file.Game, gameName)
	}

	found := opened{dna: &genes.DNA{Enabled: true}, sex: sexOf(file.Sex, genes.Male), age: -1, looks: file.Looks}

	if file.Age != nil {
		found.age = min(max(*file.Age, 0), characters.MaxAge)
	}

	for _, key := range slices.Sorted(maps.Keys(file.Genes)) {
		written := file.Genes[key]

		var allele genes.Allele

		// The first is a template, or else the place across a palette.
		into := []any{&allele.Template, &allele.Value}
		if len(written[0]) > 0 && written[0][0] != '"' {
			into = []any{&allele.Value, &allele.Second}
		}

		for index, value := range into {
			if err := json.Unmarshal(written[index], value); err != nil {
				return opened{}, fmt.Errorf("the gene %s is not written [\"template\", value] or [x, y]", key)
			}
		}

		found.dna.Genes = append(found.dna.Genes, genes.GeneValue{Gene: key, Dominant: allele, Recessive: allele})
	}

	return found, nil
}

// openRequested opens the character the application was started with, once a
// portrait is loaded to open it in: reading a DNA takes the game's genes. It
// is asked for once. Where it cannot be read the welcome screen comes up, as
// it does without one.
func (a *App) openRequested() {
	opening := a.opening
	p := a.portrait

	if opening == nil || p == nil || !p.loaded() {
		return
	}

	a.opening = nil

	what := opening.name
	if what == "" {
		what = "The DNA string"
	}

	found, err := opening.read(p.Data.Genes, p.Data.Game.String())
	if err != nil {
		warn(fmt.Errorf("open %s: %w", what, err))
		a.setError("%s could not be opened: %v", what, err)
		a.state.welcome = true

		return
	}

	// The looks and the age are kept by the character through a start, even
	// one that loads another body, so they are set before it.
	if found.age >= 0 {
		p.character.Age = found.age
	}

	looks := characters.Looks{Groups: p.character.Looks.Groups, Dressed: len(found.looks) > 0}

	for group, modifier := range found.looks {
		if _, ok := looks.Group(group); ok {
			looks.Pick(group, modifier)
		}
	}

	p.character.Looks = looks
	a.state.welcome = false

	a.start(basis{kind: basisOpened, key: opening.name, identifier: found.identifier}, found.dna, found.sex)
	a.setStatus("Opened %s", what)
}
