package ui

import (
	"time"

	mui "github.com/egoist/mygo/ui"
)

// Marathon Graphic Realism Color Tokens
var (
	ColBlack      = mui.Hex("#060708")
	ColBlack2     = mui.Hex("#111318")
	ColBlackLine  = mui.Hex("#1E222B")
	ColDarkCtrl   = mui.Hex("#14171D")
	ColDarkHover  = mui.Hex("#1E232C")
	ColDarkMuted  = mui.Hex("#8A93A0")

	ColWhite      = mui.Hex("#FFFFFF")
	ColWhiteOff   = mui.Hex("#F4F4F0")
	ColLightCtrl  = mui.Hex("#ECEEE8")
	ColLightHover = mui.Hex("#DFE2DA")
	ColLightLine  = mui.Hex("#D8DBD4")
	ColLightMuted = mui.Hex("#525A66")

	ColLime    = mui.Hex("#CCFF00")
	ColOrange  = mui.Hex("#FF4D00")
	ColCyan    = mui.Hex("#00C8F0")
	ColMagenta = mui.Hex("#FF1E6E")
	ColAlpha08 = mui.RGBA(6, 7, 8, 0.14)
	ColScrim   = mui.RGBA(6, 7, 8, 0.72)
)

// Strict Uniform Height & Layout Constants
const (
	SpineWidth      float32 = 104
	MaxContentWidth float32 = 960

	HeightURL     float32 = 84
	HeightPrimary float32 = 64
	HeightCtrl    float32 = 48
	HeightMicro   float32 = 40
	HeightNotch   float32 = 56
)

func ApplyMarathonTheme(c *mui.Context) {
	t := *mui.DarkTheme()
	t.Dark = true
	t.Background = ColBlack
	t.Surface = ColDarkCtrl
	t.SurfaceHover = ColDarkHover
	t.SurfacePressed = ColBlack2
	t.Border = ColBlackLine
	t.Text = ColWhiteOff
	t.TextMuted = ColDarkMuted
	t.Accent = ColLime
	t.AccentHover = ColLime
	t.AccentPressed = ColLime
	t.AccentText = ColBlack
	t.InactiveAccent = ColLime
	t.Focus = ColLime
	t.FocusRingWidth = 2
	t.FocusRingOffset = 0
	t.Inverse = ColBlack
	t.InverseText = ColLime
	t.Radius = 0
	t.TooltipDelay = 180 * time.Millisecond
	t.Scrollbar = ColWhite
	t.ScrollbarWidth = 8
	t.ScrollbarStyle = mui.ScrollbarStyle{
		TrackWidth: 12,
		ThumbWidth: 8,
		Square:     true,
		MinLength:  28,
		Track:      ColBlack,
		Thumb:      ColWhite,
		Hover:      ColLime,
		Active:     ColLime,
	}
	c.SetTheme(&t)
}
