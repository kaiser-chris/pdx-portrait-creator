//go:build !windows

package config

// adoptPrivate does nothing: only a package on Windows has private settings.
func (s Store) adoptPrivate() error { return nil }
