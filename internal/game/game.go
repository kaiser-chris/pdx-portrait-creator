// Package game tells which game the configured folders are for, so that the
// rest of the application can draw and save a portrait the way that game
// does.
//
// The games share their portrait files, the genes, the ethnicities and the
// DNA, but not all of how they light, assemble and keep them. Nothing in the
// files names the game, so it is told from how a folder is laid out: Europa
// Universalis 5 splits its files over three layers, Crusader Kings 3 has
// portrait folders and files the others lack, and Victoria 3 is what is left.
//
// It is plain file reading with no graphics involved, so it can run off the
// interface goroutine with the rest of a load.
package game

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/folders"
)

// Game is the game a folder is for.
type Game uint8

const (
	Unknown Game = iota
	Victoria3
	EuropaUniversalis5
	CrusaderKings3
)

func (g Game) String() string {
	switch g {
	case Victoria3:
		return "Victoria 3"
	case EuropaUniversalis5:
		return "Europa Universalis 5"
	case CrusaderKings3:
		return "Crusader Kings 3"
	}

	return "Unknown"
}

// Folders every game's root has, of which a folder with no other sign is
// taken for Victoria 3.
const (
	folderCommon = "common"
	folderGfx    = "gfx"
)

// europaLayers are the three folders Europa Universalis 5 splits its files
// over. Crusader Kings 3 has a folder that looks like a layer as well,
// tweakergui_assets, so a layer of any name does not make a folder Europa
// Universalis 5; only these do.
var europaLayers = []string{"in_game", "main_menu", "loading_screen"}

// crusaderFolders are folders only Crusader Kings 3 has: where it keeps the
// portrait types, the portrait modifiers its traits bring and the rules of
// its ruler designer, and, for a mod that touches none of its portraits, what
// its map is divided into and the families that hold it.
var crusaderFolders = []string{
	"common/portrait_types",
	"gfx/portraits/trait_portrait_modifiers",
	"gfx/portraits/customization_rules",
	"common/landed_titles",
	"common/dynasties",
	"common/dynasty_houses",
}

// crusaderDescriptor is the file a mod of Crusader Kings 3 describes itself
// in. Victoria 3 and Europa Universalis 5 describe theirs in
// .metadata/metadata.json instead, so it tells a mod of Crusader Kings 3 that
// has none of the game's own folders.
const crusaderDescriptor = "descriptor.mod"

// Detect works out which game a folder belongs to from how it is laid out.
//
// It looks where the parser library looks for the files: the folder itself,
// the game folder inside it, which is what an install folder such as
// Crusader Kings III keeps its files in, and the folder above one of the
// folders that mark a root, such as a common folder picked by mistake.
func Detect(path string) Game {
	if path == "" {
		return Unknown
	}

	candidates := []string{path, filepath.Join(path, "game")}

	for _, marker := range folders.RootMarkers {
		if strings.EqualFold(filepath.Base(path), marker) {
			candidates = append(candidates, filepath.Dir(path))
		}
	}

	for _, candidate := range candidates {
		if game := detectAt(candidate); game != Unknown {
			return game
		}
	}

	return Unknown
}

// detectAt tells the game of a folder that holds the game files itself.
func detectAt(path string) Game {
	for _, layer := range europaLayers {
		if isDirectory(filepath.Join(path, layer)) {
			return EuropaUniversalis5
		}
	}

	for _, folder := range crusaderFolders {
		if isDirectory(filepath.Join(path, filepath.FromSlash(folder))) {
			return CrusaderKings3
		}
	}

	if isFile(filepath.Join(path, crusaderDescriptor)) {
		return CrusaderKings3
	}

	if isDirectory(filepath.Join(path, folderCommon)) || isDirectory(filepath.Join(path, folderGfx)) {
		return Victoria3
	}

	return Unknown
}

// Of is the game a list of folders, in load order, is read as. Europa
// Universalis 5 and Crusader Kings 3 are told by folders and files only they
// have, while Victoria 3 shares its layout with every other game, so the last
// folder that names one of the two decides: a mod that says nothing of its
// game is read as the game it is loaded on top of. Victoria 3 otherwise,
// which is what the creator read every folder as before it told the games
// apart.
func Of(paths []string) Game {
	for index := len(paths) - 1; index >= 0; index-- {
		switch game := Detect(paths[index]); game {
		case EuropaUniversalis5, CrusaderKings3:
			return game
		}
	}

	return Victoria3
}

// OfSet is the game an opened set of folders is read as; see Of. It judges
// the roots the set resolved, which include the downloadable content of a
// game, and reads no set as Victoria 3.
func OfSet(set *folders.Set) Game {
	if set == nil {
		return Victoria3
	}

	return Of(set.Roots())
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.Mode().IsRegular()
}
