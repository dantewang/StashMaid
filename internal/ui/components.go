package ui

import (
	"stashmaid/internal/model"

	mui "github.com/egoist/mygo/ui"
)

// NotchCard renders the official Marathon L-shaped notched-corner card.
// Top body + bottom-left foot share cardBg (White or Acid Lime); bottom-right
// button shares the pitch-black canvas at rest and reveals a 2px border on hover.
func NotchCard(c *mui.Context, lime bool, body func(), footLeft func(), btnLabel, btnTip string, onClick func()) {
	cardBg := ColWhite
	notchText := ColWhite
	hoverBorder := ColWhite
	if lime {
		cardBg = ColLime
		notchText = ColLime
		hoverBorder = ColLime
	}

	mui.Column(c).FillWidth().Children(func() {
		mui.Column(c).FillWidth().Background(cardBg).Padding(22, 26, 16, 26).Children(body)

		mui.Row(c).FillWidth().AlignItems(mui.Stretch).Children(func() {
			mui.Row(c).Grow(1).MinHeight(HeightNotch).Background(cardBg).Padding(0, 20, 0, 26).AlignItems(mui.Center).Children(footLeft)

			btn := mui.ButtonBase(c).Height(HeightNotch).MinWidth(200).PaddingX(24).Center()
			if btnTip != "" {
				btn.Tooltip(btnTip)
			}
			if btn.Hovered() {
				btn.Background(ColDarkCtrl).Border(2, hoverBorder)
			} else {
				btn.Background(ColBlack).Border(2, mui.Transparent)
			}
			btn.Children(func() {
				lbl := mui.Text(c, btnLabel).FontSize(13).Bold()
				if btn.Hovered() {
					lbl.TextColor(ColLime)
				} else {
					lbl.TextColor(notchText)
				}
			})
			if btn.Clicked() && onClick != nil {
				onClick()
			}
		})
	})
}

func DarkButton(c *mui.Context, label string, height float32, tip string, onClick func()) {
	btn := mui.ButtonBase(c).Height(height).PaddingX(18).Center()
	if tip != "" {
		btn.Tooltip(tip)
	}
	if btn.Hovered() {
		btn.Background(ColDarkHover).Border(2, ColLime)
	} else {
		btn.Background(ColDarkCtrl).Border(2, mui.Transparent)
	}
	btn.Children(func() {
		t := mui.Text(c, label).FontSize(fontSizeForHeight(height)).Bold()
		if btn.Hovered() {
			t.TextColor(ColLime)
		} else {
			t.TextColor(ColWhiteOff)
		}
	})
	if btn.Clicked() && onClick != nil {
		onClick()
	}
}

func DarkToggle(c *mui.Context, label string, active bool, height float32, tip string, onClick func()) {
	btn := mui.ButtonBase(c).Height(height).PaddingX(18).Center()
	if tip != "" {
		btn.Tooltip(tip)
	}
	switch {
	case active && btn.Hovered():
		btn.Background(ColLime).Border(2, ColWhite)
	case active:
		btn.Background(ColLime).Border(2, mui.Transparent)
	case btn.Hovered():
		btn.Background(ColDarkHover).Border(2, ColLime)
	default:
		btn.Background(ColDarkCtrl).Border(2, mui.Transparent)
	}
	btn.Children(func() {
		t := mui.Text(c, label).FontSize(fontSizeForHeight(height)).Bold()
		switch {
		case active:
			t.TextColor(ColBlack)
		case btn.Hovered():
			t.TextColor(ColWhiteOff)
		default:
			t.TextColor(ColDarkMuted)
		}
	})
	if btn.Clicked() && onClick != nil {
		onClick()
	}
}

func PrimaryCTA(c *mui.Context, label string, height float32, tip string, onClick func()) {
	btn := mui.ButtonBase(c).Height(height).PaddingX(28).Center()
	if tip != "" {
		btn.Tooltip(tip)
	}
	if btn.Hovered() {
		btn.Background(ColBlack).Border(2, ColLime)
	} else {
		btn.Background(ColLime).Border(2, mui.Transparent)
	}
	btn.Children(func() {
		t := mui.Text(c, label).FontSize(fontSizeForHeight(height) + 1).Bold()
		if btn.Hovered() {
			t.TextColor(ColLime)
		} else {
			t.TextColor(ColBlack)
		}
	})
	if btn.Clicked() && onClick != nil {
		onClick()
	}
}

func LightButton(c *mui.Context, label string, height float32, tip string, onClick func()) {
	btn := mui.ButtonBase(c).Height(height).PaddingX(16).Center()
	if tip != "" {
		btn.Tooltip(tip)
	}
	if btn.Hovered() {
		btn.Background(ColLightHover).Border(2, ColBlack)
	} else {
		btn.Background(ColLightCtrl).Border(2, mui.Transparent)
	}
	btn.Children(func() {
		mui.Text(c, label).FontSize(fontSizeForHeight(height)).Bold().TextColor(ColBlack)
	})
	if btn.Clicked() && onClick != nil {
		onClick()
	}
}

func LightToggle(c *mui.Context, label string, active bool, height float32, tip string, onClick func()) {
	btn := mui.ButtonBase(c).Height(height).PaddingX(15).Center()
	if tip != "" {
		btn.Tooltip(tip)
	}
	switch {
	case active && btn.Hovered():
		btn.Background(ColLime).Border(2, ColBlack)
	case active:
		btn.Background(ColLime).Border(2, mui.Transparent)
	case btn.Hovered():
		btn.Background(ColLightHover).Border(2, ColBlack)
	default:
		btn.Background(ColLightCtrl).Border(2, mui.Transparent)
	}
	btn.Children(func() {
		t := mui.Text(c, label).FontSize(fontSizeForHeight(height))
		if active {
			t.Bold().TextColor(ColBlack)
		} else if btn.Hovered() {
			t.Bold().TextColor(ColBlack)
		} else {
			t.TextColor(ColLightMuted)
		}
	})
	if btn.Clicked() && onClick != nil {
		onClick()
	}
}

func LightInput(c *mui.Context, val *string, placeholder string, height float32, tip string, onChange func()) {
	box := mui.Row(c).FillWidth().Height(height).PaddingX(12).AlignItems(mui.Center)
	if tip != "" {
		box.Tooltip(tip)
	}
	if box.Hovered() {
		box.Background(ColLightHover).Border(2, ColBlack)
	} else {
		box.Background(ColLightCtrl).Border(2, mui.Transparent)
	}
	box.Children(func() {
		inp := mui.TextInputBase(c, val).
			Grow(1).
			FontSize(13).
			TextColor(ColBlack).
			Placeholder(placeholder).
			PlaceholderColor(ColLightMuted).
			CaretColor(ColBlack).
			SelectionColor(ColLime)
		if inp.Changed() && onChange != nil {
			onChange()
		}
	})
}

type SelectOption struct {
	Value string
	Label string
}

func DarkSelect(c *mui.Context, selected *string, options []SelectOption, height float32, tip string, onChange func()) {
	sel := mui.SelectBase(c, selected)
	sel.Trigger.Height(height).PaddingX(18).AlignItems(mui.Center).Gap(10)
	if tip != "" {
		sel.Trigger.Tooltip(tip)
	}
	if sel.Trigger.Hovered() || sel.Open() {
		sel.Trigger.Background(ColDarkHover).Border(2, ColLime)
	} else {
		sel.Trigger.Background(ColDarkCtrl).Border(2, mui.Transparent)
	}
	display := *selected
	for _, o := range options {
		if o.Value == *selected {
			display = o.Label
			break
		}
	}
	sel.Trigger.Children(func() {
		mui.Text(c, display+"  ▾").FontSize(fontSizeForHeight(height)).Bold().TextColor(ColWhiteOff)
	})
	sel.Popup(func(panel mui.Element) {
		panel.Background(ColBlack2).Border(2, ColLime).Padding(4)
		for _, o := range options {
			item := sel.Item(o.Value).Height(40).PaddingX(14).AlignItems(mui.Center)
			if item.Highlighted() {
				item.Background(ColLime)
			}
			item.Children(func() {
				t := mui.Text(c, o.Label).FontSize(13).Bold()
				if item.Highlighted() {
					t.TextColor(ColBlack)
				} else {
					t.TextColor(ColWhiteOff)
				}
			})
		}
	})
	if sel.Trigger.Changed() && onChange != nil {
		onChange()
	}
}

func LightSelect(c *mui.Context, selected *string, options []SelectOption, height float32, tip string, onChange func()) {
	sel := mui.SelectBase(c, selected)
	sel.Trigger.FillWidth().Height(height).PaddingX(12).AlignItems(mui.Center).Justify(mui.SpaceBetween)
	if tip != "" {
		sel.Trigger.Tooltip(tip)
	}
	if sel.Trigger.Hovered() || sel.Open() {
		sel.Trigger.Background(ColLightHover).Border(2, ColBlack)
	} else {
		sel.Trigger.Background(ColLightCtrl).Border(2, mui.Transparent)
	}
	display := *selected
	for _, o := range options {
		if o.Value == *selected {
			display = o.Label
			break
		}
	}
	sel.Trigger.Children(func() {
		mui.Text(c, display).FontSize(13).Bold().TextColor(ColBlack)
		mui.Text(c, "▾").FontSize(12).TextColor(ColLightMuted)
	})
	sel.Popup(func(panel mui.Element) {
		panel.Background(ColWhite).Border(2, ColBlack).Padding(4)
		for _, o := range options {
			item := sel.Item(o.Value).Height(38).PaddingX(12).AlignItems(mui.Center)
			if item.Highlighted() {
				item.Background(ColLime)
			}
			item.Children(func() {
				mui.Text(c, o.Label).FontSize(13).Bold().TextColor(ColBlack)
			})
		}
	})
	if sel.Trigger.Changed() && onChange != nil {
		onChange()
	}
}

func EngineBadge(c *mui.Context, engine model.EngineKind, height float32) {
	bg, fg := engineColors(engine)
	mui.Row(c).Height(height).PaddingX(18).Center().Background(bg).Children(func() {
		mui.Text(c, string(engine)).FontSize(fontSizeForHeight(height)).Bold().TextColor(fg)
	})
}

func engineColors(engine model.EngineKind) (mui.Color, mui.Color) {
	if engine == model.EngineYTDLP {
		return ColOrange, ColWhite
	}
	return ColCyan, ColBlack
}

func fontSizeForHeight(h float32) float32 {
	if h >= HeightPrimary {
		return 15
	}
	if h >= HeightCtrl {
		return 13
	}
	return 12
}
