package main

// This file is ours alone: upstream never touches it, so merges with
// upstream pass it by. The IDEA look's palettes live here, as
// docs/IDEA_PLAN.md §4.2 and §6.4 tell: the themes upstream defines stay
// in theme.go untouched, and ours are added beside them, picked by the
// cases theme.go holds of them.

import (
	"mayoi/internal/highlight"

	"github.com/egoist/mygo/ui"
)

// themeIslandsDark is Islands Dark, ours, in the settings beside the
// themes of upstream's.
const themeIslandsDark = "islandsdark"

// islandsDarkPalette is Islands Dark, always dark, after PyCharm's
// Islands: a charcoal frame around dark islands, the code near-white and
// told apart by tan keywords, green strings, blue functions and teal
// numbers, with the brand blue for the accent and the buttons.
//
// The chosen color active is the brand blue at half cover, as every
// palette's is a tint: the marks of lists draw it under their words,
// which an opaque one would hide.
func islandsDarkPalette() *palette {
	p := &palette{
		dark:      true,
		editor:    ui.Hex("#191a1c"),
		chrome:    ui.Hex("#212326"),
		panel:     ui.Hex("#212326"),
		border:    ui.Hex("#26282c"),
		hover:     ui.Hex("#2e2f30"),
		active:    ui.RGBA(42, 67, 113, 0.5),
		text:      ui.Hex("#d1d3d9"),
		muted:     ui.Hex("#9fa2a8"),
		faint:     ui.Hex("#73767c"),
		accent:    ui.Hex("#3871e1"),
		accentDim: ui.RGBA(56, 113, 225, 0.55),
		line:      ui.RGBA(255, 255, 255, 0.03),
		// The scheme's selection, opaque: dimmed to half over the editor,
		// as the scheme's inactive one is.
		selection: ui.Hex("#214283"),
		gutter:    ui.Hex("#4b5059"),
		gutterNow: ui.Hex("#a1a3ab"),
		status:    ui.Hex("#212326"),
		statusFg:  ui.Hex("#9fa2a8"),
		modified:  ui.Hex("#d59637"),
		danger:    ui.Hex("#f57e84"),
		match:     ui.RGBA(186, 151, 82, 0.32),
		matchNow:  ui.RGBA(242, 197, 92, 0.42),
		matchRing: ui.RGBA(242, 197, 92, 0.85),
		guide:     ui.RGBA(255, 255, 255, 0.11),
		guideNow:  ui.RGBA(255, 255, 255, 0.23),
		bracket:   ui.RGBA(255, 255, 255, 0.30),
		word:      ui.RGBA(255, 255, 255, 0.12),
		shadow:    ui.RGBA(0, 0, 0, 0.45),
		added:     ui.Hex("#73bd79"),
		changed:   ui.Hex("#70aeff"),
		removed:   ui.Hex("#de6a66"),
		// PyCharm's button, the brand blue, with white on it at 4.5:1.
		fill:     ui.Hex("#3871e1"),
		fillText: ui.Hex("#ffffff"),
		// The conflict red as a button, with a dark label, as Claude's.
		dangerFill:     ui.Hex("#de6a66"),
		dangerText:     ui.Hex("#191a1c"),
		surface:        ui.Hex("#26282c"),
		surfaceHover:   ui.Hex("#33353b"),
		surfacePressed: ui.Hex("#40434a"),
		scrollbar:      ui.RGBA(255, 255, 255, 0.2),
		inverse:        ui.Hex("#33353b"),
		inverseText:    ui.Hex("#d1d3d9"),
		// The Islands console, but for its black, which would not show on
		// a dark one.
		ansi: [16]ui.Color{
			ui.Hex("#323438"), ui.Hex("#f27481"), ui.Hex("#6bcc62"), ui.Hex("#e0ce70"),
			ui.Hex("#5594fa"), ui.Hex("#c092fa"), ui.Hex("#47ccbd"), ui.Hex("#ced0d6"),
			ui.Hex("#4e5157"), ui.Hex("#ff6b7a"), ui.Hex("#67ff59"), ui.Hex("#ffec1a"),
			ui.Hex("#3399ff"), ui.Hex("#d970ff"), ui.Hex("#40ffe9"), ui.Hex("#ffffff"),
		},
	}
	p.fillHover, p.fillPressed = p.fill.Mix(white, 0.1), p.fill.Mix(black, 0.15)
	s := &p.syntax
	s[highlight.Plain] = p.text
	s[highlight.Keyword] = ui.Hex("#cf8e6d")
	s[highlight.Type] = ui.Hex("#bcbec4")
	s[highlight.Function] = ui.Hex("#56a8f5")
	s[highlight.String] = ui.Hex("#6aab73")
	s[highlight.Number] = ui.Hex("#2aacb8")
	s[highlight.Comment] = ui.Hex("#7a7e85")
	s[highlight.Operator] = ui.Hex("#bcbec4")
	s[highlight.Punctuation] = ui.Hex("#bcbec4")
	s[highlight.Constant] = ui.Hex("#c77dbb")
	s[highlight.Builtin] = ui.Hex("#8888c6")
	s[highlight.Tag] = ui.Hex("#d5b778")
	s[highlight.Attribute] = ui.Hex("#bcbec4")
	s[highlight.Variable] = ui.Hex("#dfe1e5")
	s[highlight.Heading] = ui.Hex("#cf8e6d")
	s[highlight.Deleted] = p.removed
	s[highlight.Inserted] = p.added
	return p
}

var islandsDarkPal = islandsDarkPalette().derive()

// stripeHi is the highlight behind a tool window's chosen button on a
// stripe, ours: the chosen color as it is, a tint like every palette's.
func (p *palette) stripeHi() ui.Color {
	return p.active
}
