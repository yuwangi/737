package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/filepicker"
	tea "github.com/charmbracelet/bubbletea"
)

type FilePickerModel struct {
	filepicker filepicker.Model
	selected   string
	err        error
}

func NewFilePicker() FilePickerModel {
	fp := filepicker.New()
	fp.AllowedTypes = []string{".csv", ".xlsx"}
	
	// Get current working directory for initial path
	cwd, _ := os.Getwd()
	fp.CurrentDirectory = cwd
	
	return FilePickerModel{
		filepicker: fp,
	}
}

func (m FilePickerModel) Init() tea.Cmd {
	return m.filepicker.Init()
}

func (m FilePickerModel) Update(msg tea.Msg) (FilePickerModel, tea.Cmd) {
	var cmd tea.Cmd
	m.filepicker, cmd = m.filepicker.Update(msg)

	// Check if a file was selected
	if didSelect, path := m.filepicker.DidSelectFile(msg); didSelect {
		m.selected = path
	}

	// Check if there was an error
	if didSelect, _ := m.filepicker.DidSelectDisabledFile(msg); didSelect {
		m.err = fmt.Errorf("不支持的文件类型")
	}

	return m, cmd
}

func (m FilePickerModel) View() string {
	if m.err != nil {
		return ErrorStyle.Render(m.err.Error()) + "\n\n按 Q 返回"
	}

	if m.selected != "" {
		return TitleStyle.Render(fmt.Sprintf("已选择: %s", m.selected)) + "\n\n按回车确认，或按 Q 重新选择"
	}

	var s strings.Builder
	s.WriteString(m.filepicker.View())
	return s.String()
}
