package ui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors
	PrimaryColor   = lipgloss.Color("#7D56F4")
	SecondaryColor = lipgloss.Color("#13ADC7")
	AccentColor    = lipgloss.Color("#04B575")
	ErrorColor     = lipgloss.Color("#ED4337")
	BgColor        = lipgloss.Color("#1A1B26")
	FgColor        = lipgloss.Color("#C0CAF5")

	// Styles
	MainStyle = lipgloss.NewStyle().
			Foreground(FgColor).
			Background(BgColor).
			Padding(1, 2)

	HeaderStyle = lipgloss.NewStyle().
			Foreground(PrimaryColor).
			Bold(true).
			PaddingBottom(1).
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(PrimaryColor)

	TitleStyle = lipgloss.NewStyle().
			Foreground(SecondaryColor).
			Bold(true).
			MarginLeft(2)

	ItemStyle = lipgloss.NewStyle().
			PaddingLeft(4)

	SelectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(AccentColor).
				Bold(true)

	ButtonStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFF")).
			Background(PrimaryColor).
			Padding(0, 3).
			Margin(1, 1).
			Bold(true)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ErrorColor).
			Bold(true).
			Padding(1)

	LogStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#565F89")).
			Italic(true)

	AccentStyle = lipgloss.NewStyle().Foreground(AccentColor)

	// Box UI
	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(PrimaryColor).
			Padding(1, 3).
			Margin(1)
)
