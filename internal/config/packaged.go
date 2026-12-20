package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// The application from the Microsoft Store used to keep its settings in a
// private copy of %AppData% that Windows gives a package. It now shares them
// with the other builds; see packaging/msix/AppxManifest.xml. What it kept
// privately is carried over, so that an update does not lose the folders and
// the layout somebody set up.

// privateRoaming is the private copy of %AppData% of a package, by the name
// of its family.
func privateRoaming(local, family string) string {
	return filepath.Join(local, "Packages", family, "LocalCache", "Roaming")
}

// adopt copies the files of a store from a folder they were kept in before,
// unless the store has settings already: those are newer, or another build's
// that is in use.
func (s Store) adopt(from string) error {
	if _, err := os.Stat(s.SettingsPath()); !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	// The settings go last, so that a copy interrupted halfway is made again
	// on the next start.
	for _, name := range []string{layoutFileName, placementFileName, settingsFileName} {
		data, err := os.ReadFile(filepath.Join(from, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}

		if err != nil {
			return err
		}

		if err := os.WriteFile(filepath.Join(s.dir, name), data, 0o644); err != nil {
			return err
		}
	}

	return nil
}
