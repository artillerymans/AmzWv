package ui

import (
	"image/color"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Theme resolves the ledger palette. Every value is a foreground color; the
// terminal owns the page. The payable total is the only reversed element.
type Theme struct {
	Dark    bool
	NoColor bool
	Ink     color.Color
	Sand    color.Color
	Moss    color.Color
	Indigo  color.Color
	Red     color.Color
	Gold    color.Color
}

func newTheme(dark, noColor bool) Theme {
	pick := func(light, darkHex string) color.Color {
		if noColor {
			return lipgloss.NoColor{}
		}
		if dark {
			return lipgloss.Color(darkHex)
		}
		return lipgloss.Color(light)
	}
	return Theme{
		Dark:    dark,
		NoColor: noColor,
		Ink:     pick("#1F2328", "#E8E4D9"),
		Sand:    pick("#7C7466", "#B3AA98"),
		Moss:    pick("#4F6B55", "#95B29A"),
		Indigo:  pick("#3F4E9C", "#A6B4EF"),
		Red:     pick("#A93535", "#E38179"),
		Gold:    pick("#8A6100", "#E6B450"),
	}
}

func (t Theme) ink() lipgloss.Style        { return lipgloss.NewStyle().Foreground(t.Ink) }
func (t Theme) inkBold() lipgloss.Style    { return t.ink().Bold(true) }
func (t Theme) sand() lipgloss.Style       { return lipgloss.NewStyle().Foreground(t.Sand) }
func (t Theme) moss() lipgloss.Style       { return lipgloss.NewStyle().Foreground(t.Moss) }
func (t Theme) mossBold() lipgloss.Style   { return t.moss().Bold(true) }
func (t Theme) mossLabel() lipgloss.Style  { return t.mossBold().Underline(true) }
func (t Theme) indigo() lipgloss.Style     { return lipgloss.NewStyle().Foreground(t.Indigo) }
func (t Theme) indigoBold() lipgloss.Style { return t.indigo().Bold(true) }
func (t Theme) red() lipgloss.Style        { return lipgloss.NewStyle().Foreground(t.Red) }
func (t Theme) redBold() lipgloss.Style    { return t.red().Bold(true) }
func (t Theme) goldBold() lipgloss.Style   { return lipgloss.NewStyle().Foreground(t.Gold).Bold(true) }

func (t Theme) inputStyles() textinput.Styles {
	blurred := textinput.StyleState{
		Text:        t.ink(),
		Placeholder: t.sand(),
		Suggestion:  t.sand(),
		Prompt:      t.sand(),
	}
	focused := blurred
	focused.Text = t.ink().Underline(true)
	return textinput.Styles{
		Focused: focused,
		Blurred: blurred,
		Cursor: textinput.CursorStyle{
			Color: t.Indigo,
			Shape: tea.CursorBlock,
			Blink: true,
		},
	}
}
