//go:build !windows

package main

import "unsafe"

func applyTitleBarTheme(_ unsafe.Pointer, _ bool) {}
