//go:build !windows

package main

// SimulateRune is a stub for non-windows platforms.
func SimulateRune(char rune) {
	// No-op
}

// SimulateVirtualKey is a stub for non-windows platforms.
func SimulateVirtualKey(vkCode uint16) {
	// No-op
}
