package app

import "runtime"

// shortcut names a keyboard shortcut as it is pressed on this system. Dear
// ImGui swaps Command and Control on a Mac, so what handleShortcuts reads as
// Ctrl is the Command key there, and the interface has to call it that.
func shortcut(keys string) string {
	return shortcutOn(runtime.GOOS, keys)
}

func shortcutOn(system, keys string) string {
	if system == "darwin" {
		return "Cmd+" + keys
	}

	return "Ctrl+" + keys
}
