package ui

import (
	"strings"

	"github.com/yuwangi/neo4j-importer/importer"
)

type CompletionViewModel struct {
	Rules  []importer.CompletionRule
	Cursor int
}

func (m Model) renderCompletion() string {
	var s strings.Builder
	s.WriteString(TitleStyle.Render("✨ 空值补齐规则配置"))
	s.WriteString("\n\n")

	if len(m.config.CompletionRules) == 0 {
		s.WriteString(LogStyle.Render("  [当前无任何补齐规则，数据缺失将导致空属性]"))
		s.WriteString("\n\n")
		s.WriteString(ButtonStyle.Render("添加规则 (TBD)"))
	} else {
		// Render rules...
	}

	s.WriteString("\n" + LogStyle.Render("q 返回主菜单"))
	return s.String()
}
