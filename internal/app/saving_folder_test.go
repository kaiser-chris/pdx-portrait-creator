package app

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/game"
	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// TestCharacterFolderOf checks that every game keeps its characters where it
// does, and that a game not told apart keeps them as Victoria 3, as every
// folder did before the games were told apart.
func TestCharacterFolderOf(t *testing.T) {
	for of, want := range map[game.Game]string{
		game.Unknown:            genes.FolderDNA.Path,
		game.Victoria3:          genes.FolderDNA.Path,
		game.EuropaUniversalis5: genes.FolderPersistentDNA.Path,
		game.CrusaderKings3:     genes.FolderDNA.Path,
	} {
		if got := characterFolderOf(of); got != want {
			t.Errorf("characterFolderOf(%v) = %q, want %q", of, got, want)
		}
	}
}
