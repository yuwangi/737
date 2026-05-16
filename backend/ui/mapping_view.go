package ui

import (
	"fmt"
	"strings"

	"github.com/yuwangi/neo4j-importer/importer"
)

type MappingViewModel struct {
	Headers []string
	Mapping []importer.MappingRule
	Cursor  int
	TypeIdx int
	Types   []string
}

func NewMappingView(headers []string) MappingViewModel {
	mapping := make([]importer.MappingRule, len(headers))
	for i, h := range headers {
		mapping[i] = importer.MappingRule{
			ColumnName: h,
			Property:   h,
			DataType:   "string",
		}
	}
	return MappingViewModel{
		Headers: headers,
		Mapping: mapping,
		Types:   []string{"string", "int", "float", "bool"},
	}
}

func (m MappingViewModel) View() string {
	var s strings.Builder
	s.WriteString(TitleStyle.Render("字段映射配置 (CSV -> Neo4j)"))
	s.WriteString("\n\n")
	s.WriteString(fmt.Sprintf("%-20s | %-20s | %-10s\n", "文件列名", "Neo4j 属性名", "数据类型"))
	s.WriteString(strings.Repeat("-", 55) + "\n")

	for i, rule := range m.Mapping {
		style := ItemStyle
		if i == m.Cursor {
			style = SelectedItemStyle
		}

		s.WriteString(style.Render(fmt.Sprintf("%-20s -> %-20s [%-10s]", rule.ColumnName, rule.Property, rule.DataType)))
		s.WriteString("\n")
	}

	s.WriteString("\n" + LogStyle.Render("方向键移动 | Tab 切换类型 | q 返回"))
	return s.String()
}
