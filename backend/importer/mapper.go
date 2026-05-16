package importer

import (
	"fmt"
	"strings"
)

type MappingRule struct {
	ColumnName string
	Property   string
	DataType   string // string, int, float, bool
}

type CompletionRule struct {
	ColumnName   string
	DefaultValue string
	Strategy     string // "default", "smart"
}

type ImportConfig struct {
	Label           string
	Relationship    string
	Mappings        []MappingRule
	CompletionRules []CompletionRule
}

func ApplyMapping(headers []string, row []string, config ImportConfig) map[string]interface{} {
	result := make(map[string]interface{})
	headerMap := make(map[string]int)
	for i, h := range headers {
		headerMap[h] = i
	}

	for _, mapping := range config.Mappings {
		colIdx, ok := headerMap[mapping.ColumnName]
		var val string
		if ok && colIdx < len(row) {
			val = row[colIdx]
		}

		// Apply completion rules if value is empty
		if val == "" {
			for _, rule := range config.CompletionRules {
				if rule.ColumnName == mapping.ColumnName {
					val = rule.DefaultValue
					break
				}
			}
		}

		result[mapping.Property] = convertType(val, mapping.DataType)
	}

	return result
}

func convertType(val string, dataType string) interface{} {
	switch strings.ToLower(dataType) {
	case "int":
		var i int
		fmt.Sscanf(val, "%d", &i)
		return i
	case "float":
		var f float64
		fmt.Sscanf(val, "%f", &f)
		return f
	case "bool":
		return strings.ToLower(val) == "true" || val == "1"
	default:
		return val
	}
}
