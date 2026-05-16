package importer

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

type DataPreview struct {
	Headers []string
	Rows    [][]string
}

func ReadPreview(path string, maxRows int) (*DataPreview, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".csv":
		return readCSVPreview(path, maxRows)
	case ".xlsx":
		return readXLSXPreview(path, maxRows)
	default:
		return nil, fmt.Errorf("不支持的文件格式: %s", ext)
	}
}

func readCSVPreview(path string, maxRows int) (*DataPreview, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("文件为空")
	}

	preview := &DataPreview{
		Headers: records[0],
	}

	for i := 1; i < len(records) && i <= maxRows; i++ {
		preview.Rows = append(preview.Rows, records[i])
	}

	return preview, nil
}

func readXLSXPreview(path string, maxRows int) (*DataPreview, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sheet := f.GetSheetName(0)
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("工作表为空")
	}

	preview := &DataPreview{
		Headers: rows[0],
	}

	for i := 1; i < len(rows) && i <= maxRows; i++ {
		preview.Rows = append(preview.Rows, rows[i])
	}

	return preview, nil
}
