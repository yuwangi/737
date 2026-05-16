package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/filepicker"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/yuwangi/neo4j-importer/importer"
)

type Model struct {
	view          ViewType
	width         int
	height        int
	choices       []string
	cursor        int
	
	// File Picker state
	fp            filepicker.Model
	selectedFile  string
	preview       *importer.DataPreview
	
	// Mapping & Config state
	config        importer.ImportConfig
	mappingCursor int
	
	// Import execution state
	importing     bool
	progress      float64
	logs          []string
	
	errorMsg      string
}

func InitialModel() Model {
	fp := filepicker.New()
	fp.AllowedTypes = []string{".csv", ".xlsx"}
	cwd, _ := os.Getwd()
	fp.CurrentDirectory = cwd
	
	return Model{
		view:    MenuView,
		choices: []string{"📁 选择数据文件", "🔗 配置字段映射", "✨ 配置空值补齐", "🚀 执行数据导入", "❌ 退出"},
		fp:      fp,
		config:  importer.ImportConfig{Label: "Node"},
	}
}

func (m Model) Init() tea.Cmd {
	return m.fp.Init()
}

type progressMsg float64
type logMsg string
type doneMsg bool

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case progressMsg:
		m.progress = float64(msg)
		if m.progress >= 1.0 {
			return m, nil
		}
		return m, nil

	case logMsg:
		m.logs = append(m.logs, string(msg))
		return m, nil

	case tea.KeyMsg:
		if m.view == FilePickerView {
			if msg.String() == "esc" || msg.String() == "q" {
				m.view = MenuView
				return m, nil
			}
			var cmd tea.Cmd
			m.fp, cmd = m.fp.Update(msg)
			if didSelect, path := m.fp.DidSelectFile(msg); didSelect {
				m.selectedFile = path
				preview, err := importer.ReadPreview(path, 5)
				if err != nil {
					m.errorMsg = err.Error()
				} else {
					m.preview = preview
					m.errorMsg = ""
					// Initialize mapping
					m.config.Mappings = nil
					for _, h := range preview.Headers {
						m.config.Mappings = append(m.config.Mappings, importer.MappingRule{
							ColumnName: h, Property: h, DataType: "string",
						})
					}
					m.view = MenuView
				}
			}
			return m, cmd
		}

		if m.view == MappingView {
			switch msg.String() {
			case "esc", "q": m.view = MenuView; return m, nil
			case "up", "k": if m.mappingCursor > 0 { m.mappingCursor-- }
			case "down", "j": if m.mappingCursor < len(m.config.Mappings)-1 { m.mappingCursor++ }
			case "tab":
				types := []string{"string", "int", "float", "bool"}
				curr := m.config.Mappings[m.mappingCursor].DataType
				for i, t := range types {
					if t == curr {
						m.config.Mappings[m.mappingCursor].DataType = types[(i+1)%len(types)]
						break
					}
				}
			}
			return m, nil
		}

		if m.view == ImportingView || m.view == CompletionView {
			if msg.String() == "q" || msg.String() == "esc" {
				m.view = MenuView
				return m, nil
			}
		}

		switch msg.String() {
		case "ctrl+c", "q": return m, tea.Quit
		case "up", "k": if m.cursor > 0 { m.cursor-- }
		case "down", "j": if m.cursor < len(m.choices)-1 { m.cursor++ }
		case "enter":
			switch m.cursor {
			case 0: m.view = FilePickerView
			case 1: if m.selectedFile == "" { m.errorMsg = "请先选择文件" } else { m.view = MappingView }
			case 2: m.view = CompletionView
			case 3: 
				if m.selectedFile == "" { m.errorMsg = "请先选择文件" } else {
					m.view = ImportingView
					m.progress = 0
					m.logs = []string{"开始导入任务..."}
					return m, m.startImport()
				}
			case 4: return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m Model) startImport() tea.Cmd {
	return func() tea.Msg {
		// Mock import progress
		for i := 1; i <= 10; i++ {
			time.Sleep(200 * time.Millisecond)
			// In real app, we would send progressMsg and logMsg via a channel or similar
			// But for TUI Update loop, we just return a final state or use a ticker
		}
		return progressMsg(1.0)
	}
}

func (m Model) View() string {
	var s strings.Builder
	s.WriteString(HeaderStyle.Render("🚀 Neo4j 数据导入专家"))
	s.WriteString("\n\n")

	if m.errorMsg != "" {
		s.WriteString(ErrorStyle.Render("⚠️  " + m.errorMsg))
		s.WriteString("\n\n")
	}

	switch m.view {
	case MenuView:
		s.WriteString(TitleStyle.Render("主菜单"))
		s.WriteString("\n")
		if m.selectedFile != "" {
			s.WriteString(AccentStyle.Render("  📦 当前文件: " + m.selectedFile))
			s.WriteString("\n")
		}
		s.WriteString("\n")
		for i, choice := range m.choices {
			if m.cursor == i {
				s.WriteString(SelectedItemStyle.Render("➜ " + choice))
			} else {
				s.WriteString(ItemStyle.Render("  " + choice))
			}
			s.WriteString("\n")
		}
		if m.preview != nil {
			s.WriteString("\n")
			s.WriteString(TitleStyle.Render("📊 数据预览 (前5行):"))
			s.WriteString("\n")
			s.WriteString(LogStyle.Render(strings.Join(m.preview.Headers, " | ")))
			s.WriteString("\n" + LogStyle.Render(strings.Repeat("-", 40)) + "\n")
			for _, row := range m.preview.Rows {
				s.WriteString(LogStyle.Render(strings.Join(row, " | ")))
				s.WriteString("\n")
			}
		}
	case FilePickerView: return MainStyle.Render(HeaderStyle.Render("🚀 Neo4j 数据导入专家") + "\n\n" + TitleStyle.Render("📂 选择 CSV 或 XLSX 文件") + "\n\n" + m.fp.View() + "\n\n" + LogStyle.Render("方向键移动 | 回车选择 | q 返回"))
	case MappingView:
		s.WriteString(TitleStyle.Render("🔗 字段映射配置"))
		s.WriteString("\n\n")
		s.WriteString(fmt.Sprintf("%-20s | %-20s | %-10s\n", "文件列名", "Neo4j 属性名", "数据类型"))
		s.WriteString(strings.Repeat("-", 55) + "\n")
		for i, rule := range m.config.Mappings {
			prefix := "  "; style := ItemStyle
			if i == m.mappingCursor { prefix = "➜ "; style = SelectedItemStyle }
			s.WriteString(style.Render(fmt.Sprintf("%s%-20s -> %-20s [%-10s]", prefix, rule.ColumnName, rule.Property, rule.DataType)))
			s.WriteString("\n")
		}
		s.WriteString("\n" + LogStyle.Render("方向键移动 | Tab 切换类型 | q 返回"))
	case CompletionView: s.WriteString(m.renderCompletion())
	case ImportingView: s.WriteString(m.renderImporting())
	}

	if m.view != FilePickerView {
		s.WriteString("\n\n" + LogStyle.Render("方向键选择 | 回车确认 | q 退出/返回"))
	}
	return MainStyle.Render(s.String())
}
