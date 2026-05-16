package ui

type ViewType int

const (
	MenuView ViewType = iota
	FilePickerView
	MappingView
	CompletionView
	ImportingView
)
