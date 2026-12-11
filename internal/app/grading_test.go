package app

import (
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-portrait-creator/internal/game"
)

// TestGradingOf checks that every game is graded and keeps its characters as
// it does, and that a game not told apart is read as Victoria 3, as every
// folder was before the games were told apart.
func TestGradingOf(t *testing.T) {
	cases := []struct {
		of          game.Game
		graded      game.Game
		environment string
		characters  string
	}{
		{game.Unknown, game.Victoria3, "environment_standard", genes.FolderDNA.Path},
		{game.Victoria3, game.Victoria3, "environment_standard", genes.FolderDNA.Path},
		{game.EuropaUniversalis5, game.EuropaUniversalis5, "portrait_editor", genes.FolderPersistentDNA.Path},
		{game.CrusaderKings3, game.CrusaderKings3, "environment_head", genes.FolderDNA.Path},
	}

	for _, test := range cases {
		grading := gradingOf(test.of)

		if grading.game != test.graded || grading.defaultEnvironment != test.environment || grading.grade == nil {
			t.Errorf("gradingOf(%v) = %v starting in %q, want %v starting in %q",
				test.of, grading.game, grading.defaultEnvironment, test.graded, test.environment)
		}

		if got := characterFolderOf(test.of); got != test.characters {
			t.Errorf("characterFolderOf(%v) = %q, want %q", test.of, got, test.characters)
		}
	}
}
