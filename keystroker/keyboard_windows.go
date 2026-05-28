//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	procSendInput    = user32.NewProc("SendInput")
)

const (
	inputKeyboard    = 1
	keyeventfKeyUp   = 0x0002
	keyeventfUnicode = 0x0004
)

// inputX64 represents the INPUT structure on 64-bit Windows.
type inputX64 struct {
	inputType uint32
	_         uint32 // padding
	wVk       uint16
	wScan     uint16
	dwFlags   uint32
	time      uint32
	_         uint32 // padding
	extraInfo uintptr
}

// sendInputX64 sends a single keyboard input event.
func sendInputX64(wVk, wScan uint16, dwFlags uint32) {
	var inp inputX64
	inp.inputType = inputKeyboard
	inp.wVk = wVk
	inp.wScan = wScan
	inp.dwFlags = dwFlags

	_, _, _ = procSendInput.Call(
		1,
		uintptr(unsafe.Pointer(&inp)),
		unsafe.Sizeof(inp),
	)
}

// SimulateRune sends key down and key up events for a unicode character.
func SimulateRune(char rune) {
	// Send KEYEVENTF_UNICODE
	sendInputX64(0, uint16(char), keyeventfUnicode)
	sendInputX64(0, uint16(char), keyeventfUnicode|keyeventfKeyUp)
}

// SimulateVirtualKey sends key down and key up events for a virtual key code.
func SimulateVirtualKey(vkCode uint16) {
	sendInputX64(vkCode, 0, 0)
	sendInputX64(vkCode, 0, keyeventfKeyUp)
}
