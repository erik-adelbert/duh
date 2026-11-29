// Copyright (c) 2026 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tui

import (
	"os"
	"runtime"

	"github.com/charmbracelet/x/term"
)

var NO_COLOR = NoColor()

func AltScreen(on bool) string {
	if on {
		return ANSIAltScreenOn + ANSIClear + ANSIHome + ANSICursorOff
	}

	return ANSIAltScreenOff + ANSICursorOn
}

const (
	ANSIRed      = "\033[31m"
	ANSIGreen    = "\033[32m"
	ANSIYellow   = "\033[33m"
	ANSIBlue     = "\033[34m"
	ANSIMagenta  = "\033[35m"
	ANSICyan     = "\033[36m"
	ANSIDarkGrey = "\033[48;2;40;40;40m"
	ANSIReset    = "\033[0m"

	ANSIBlackOnDarkGrey = "\x1b[30;100m"

	ANSIInvertedColor = "\033[7m"

	ANSIHome  = "\033[H"
	ANSIClear = "\033[2J"
	ANSICLS   = ANSIHome + ANSIClear

	ANSICursorOff = "\033[?25l"
	ANSICursorOn  = "\033[?25h"

	ANSIBold = "\033[1m"
)

const (
	ANSIAltScreenOn  = "\033[?1049h"
	ANSIAltScreenOff = "\033[?1049l"
)

func bandColorIndex(i, w int) int {
	switch {
	case i < w/4:
		return 0
	case i < w/2:
		return 1
	case i < 3*w/4:
		return 2
	}

	return 3
}

func barColorVu(i, w int) Colorizer {
	switch {
	case w == 0:
		return Green
	case 100*i > 87*w:
		return Red
	case 100*i > 55*w:
		return Yellow
	}

	return Green
}

func Bold(s string) string {
	return ANSIBold + s + ANSIReset
}

type Colorizer func(string) string

func mkColorizer(color string) Colorizer {
	if NO_COLOR {
		return func(s string) string {
			return s
		}
	}

	return func(s string) string {
		return color + s + ANSIReset
	}
}

var (
	Red    = mkColorizer(ANSIRed)
	Green  = mkColorizer(ANSIGreen)
	Blue   = mkColorizer(ANSIBlue)
	Yellow = mkColorizer(ANSIYellow)
	Cyan   = mkColorizer(ANSICyan)

	DarkGrey    = mkColorizer(ANSIDarkGrey)
	InvDarkGrey = mkColorizer(ANSIBlackOnDarkGrey)

	Invert = mkColorizer(ANSIInvertedColor)
)

// NoColor checks if the terminal should disable color output.
func NoColor() bool {
	if runtime.GOOS == "js" && runtime.GOARCH == "wasm" {
		return false
	}

	return os.Getenv("NO_COLOR") != "" ||
		os.Getenv("TERM") == "dumb" ||
		!term.IsTerminal(os.Stdout.Fd())
}
