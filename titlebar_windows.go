//go:build windows

package main

import (
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// applyTitleBarTheme switches the native title bar between light and dark.
// Wails v3.1.0 only applies the window theme at creation, so runtime toggles
// reuse its Windows helper.
// shortcut: depends on Wails' internal w32 package; switch to a public Wails setter when one exists.
func applyTitleBarTheme(handle unsafe.Pointer, dark bool) {
	if handle == nil {
		return
	}
	hwnd := w32.HWND(uintptr(handle))
	w32.SetTheme(uintptr(handle), dark)
	if w32.IsWindowsVersionAtLeast(10, 0, 22000) {
		return
	}
	// Windows 10 keeps painting the old title bar until the frame is recreated,
	// so briefly drop and restore WS_CAPTION.
	const flags = w32.SWP_NOMOVE | w32.SWP_NOSIZE | w32.SWP_NOZORDER | w32.SWP_NOACTIVATE | w32.SWP_FRAMECHANGED
	style := w32.GetWindowLong(hwnd, w32.GWL_STYLE)
	w32.SetWindowLong(hwnd, w32.GWL_STYLE, uint32(style&^w32.WS_CAPTION))
	w32.SetWindowPos(hwnd, 0, 0, 0, 0, 0, flags)
	w32.SetWindowLong(hwnd, w32.GWL_STYLE, uint32(style))
	w32.SetWindowPos(hwnd, 0, 0, 0, 0, 0, flags)
}
