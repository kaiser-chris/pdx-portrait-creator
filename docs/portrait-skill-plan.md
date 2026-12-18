# Plan: a portrait skill for LLM agents

The goal is a skill, in a repository of its own next to the portrait creator,
with which an agent makes a character's portrait from a description or from
reference pictures, as pdx-translate lets one translate a mod: the agent makes
the creative decisions, and a command line tool gives it the context, draws
what it made, checks it and writes it.

Everything the tool would need is in `internal/app` of the portrait creator
today, mixed with the interface, where no other module can import it. So the
first and largest part of the work is to move the portrait itself, everything
but the interface, into the libraries, where both the creator and the tool use
it: what follows from the game's files alone into pdx-parser-go, and what
needs meshes, textures or the GPU into pdx-asset-go.

## Where the code goes

pdx-parser-go is layered from the script language to the games, and stays
plain Go without a dependency. It gets the rules of how the games use their
portrait files together:

| Package | What it does | Depends on |
|---|---|---|
| `game` | Which game a set of folders is, from how they are laid out. | `folders` |
| `character` | How the game puts a portrait together, with the game's own default where its files do not say; the catalogue of the genes by category and name; which accessory genes a DNA gives and which are clothes; the parts, props and tags the accessory genes and portrait modifiers draw; and the character as its genes, sex and age: its DNA, the portrait modifiers it is dressed in, which of them are drawn and in what order, the attributes, decals, skin override and colour shift it is drawn with, and why a gene does nothing. | `game`, `genes`, `portrait`, the game packages |

Each game's package also gets the assembly that game itself draws with,
`DefaultAssembly`. The genes get `DNA.Dominant` and
`AccessoryGene.TemplatesByIndex`.

pdx-asset-go is layered from the file formats to the GPU, and only `render`
needs raylib. Two packages are added on top, keeping that rule:

| Package | What it does | Depends on |
|---|---|---|
| `portrait` | Plain Go. What a character draws as meshes and textures: the textures its decals and skin overrides name, reading everything a portrait is made from and building its body and head, seated on each other. | `entity`, `model`, `texture`, pdx-parser-go's `character` |
| `studio` | The portrait on the GPU: its models morphed, posed and dressed, with their props and decals, lit by the game's environments and graded as the game grades them, seen through its cameras or framed on the face or the figure, and drawn into a picture, such as the creator's export. | `portrait`, `render`, `state`, `anim` |

What stays in the creator is the interface: the panels, the dialogs, the
settings, the project of portrait modifiers, the clipboard, the loading on
goroutines of its own, and which modifier is tried on or edited.

## Phases

1. **Foundation** (pdx-parser-go). The game, the assembly, the catalogue,
   which accessory genes a DNA gives and which are clothes, and the parts,
   props and tags the accessory genes and portrait modifiers draw. The
   creator uses them; `internal/game` goes.
2. **The character** (pdx-parser-go `character`). The genes as a character
   has them, its DNA, the portrait modifiers it is dressed in and the game's
   rules for which are drawn and in what order, the attributes, the decals,
   the skin override and the colour shift it draws with, and why a gene
   changes nothing. The creator's `character` keeps only what of the portrait
   has to be drawn again. Reading the textures the decals and overrides name
   is left to phase 3, and laying them to `studio`.
3. **Reading a portrait** (pdx-asset-go `portrait`). Everything a portrait
   is made from read from a set of folders in one call, `Read`, with the
   palettes and the textures the genes name, and the head and the body built
   and seated, `Build`, `Body` and `Head`. The creator's load runs it on its
   goroutine. What needs the renderer stays for `studio`: which blend modes
   it knows, the head following and welded to the body, and A Game of
   Thrones' marked decals.
4. **`studio`** (pdx-asset-go `studio`). Uploading, morphing, decals,
   colours, props, the animations posed by a clock that is given rather than
   raylib's frame time, the environment, the camera and the grading,
   framing, and drawing into a picture of any size. Cubemaps and animations
   are read off the thread that draws, or there and then where the studio is
   `Blocking`, for a tool that draws one picture and stops, which `Update`
   dresses, colours and morphs a character for at once. Which portrait
   modifiers an animation gives went to pdx-parser-go's `character`. The
   creator keeps its interface over it: when to dress, colour and morph, the
   delay before a highlight, and the export's dialogs.
5. **Saving** (pdx-parser-go `character` and `script`). Where a game keeps
   its characters, `CharacterFolder`; a character's DNA laid over the one in
   the file, `Saved`; as a definition with its DNA string above it,
   `Definition`, or as the game writes it out, `Persistent`; and put into a
   file without touching the rest of it or leaving it half written,
   `script.PutDefinitionFile`. The rules are the same for every game but
   where a game says otherwise, so they stayed in `character` rather than
   the game packages. The creator keeps its dialogs, its identifier and
   which file a DNA is kept in.
6. **Release.** Tag pdx-parser-go, then pdx-asset-go requiring it, require
   both in the creator, check with `GOWORK=off`, release the creator.
7. **The skill**, `pdx-portrait-skill` next to the creator, laid out like
   pdx-translate: `cmd/pdx-portrait`, `SKILL.md`, `references/`, wrappers in
   `scripts/`, release workflow for Windows and Linux. Its first commands:
   - `settings`: the game and mod folders of this computer, read from the
     creator's settings where it has them;
   - `new`: a working file from scratch, an ethnicity, a character of the
     game or a DNA string;
   - `show`, `genes`, `ethnicities`: the character and what can be set, in
     compact text with the catalogue's names;
   - `set`: a JSON object of changes, checked, the only way to write;
   - `colour`: the nearest place in the game's palettes to a colour;
   - `render`: front, three-quarter and profile pictures of the face, beside a
     reference picture, and labelled contact sheets of genes,
     of every style of hair or beard, or of the ethnicities. The reference can
     be cut to the head and mirrored.
     Only the head is drawn, never the body: the face is what matters, and a
     picture of a naked body trips the safeguards of a language model and
     ends its session;
   - `validate`: unknown genes, templates a sex lacks, genes changed that do
     nothing at the character's sex and age;
   - `export`: into a mod, or as a DNA string or persistent DNA. A picture of
     the whole character stays with the creator.

Every phase leaves both the creator and the library building and their tests
passing, and moves the creator's tests of what moved into the library.

## Open questions

- How long reading a portrait takes, which decides whether the tool needs a
  cache or a mode that stays running. Measured in phase 4 on a man from
  scratch: reading takes 0.4 to 0.6 seconds, building and dressing him 0.2
  to 0.7, and drawing him 0.06, about two seconds a picture at most with the
  window, so the tool can read everything anew for every command.
- Whether the tool should also draw without a display. It draws in a hidden
  window, which needs one.
