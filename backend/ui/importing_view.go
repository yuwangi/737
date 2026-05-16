package ui

import (
	"fmt"
	"strings"
)

func (m Model) renderImporting() string {
	var s strings.Builder
	s.WriteString(TitleStyle.Render("📥 正在导入数据..."))
	s.WriteString("\n\n")

	// Simplified progress bar
	width := 40
	filled := int(m.progress * float64(width))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	
	s.WriteString(fmt.Sprintf("[%s] %.0f%%\n\n", bar, m.progress*100))
	
	s.WriteString(TitleStyle.Render("操作日志:"))
	s.WriteString("\n")
	for i := len(m.logs) - 1; i >= 0 && i >= len(m.logs)-5; i-- {
		s.WriteString(LogStyle.Render(m.logs[i]))
		s.WriteString("\n")
	}

	if m.progress >= 1.0 {
		s.WriteString("\n" + AccentStyle.Render("🎉 导入完成！") + "\n")
		s.WriteString(LogStyle.Render("按 q 返回主菜单"))
	}

	return s.String()
}
