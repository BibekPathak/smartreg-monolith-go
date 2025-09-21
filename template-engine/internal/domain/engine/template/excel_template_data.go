package template

import (
	"github.com/xuri/excelize/v2"
)

type ExcelTemplateData struct {
	ExcelTemplateType ExcelTemplateType `json:"excelTemplateType"`
	ReportTemplateMap map[string]any    `json:"reportTemplateMap"`
	Workbook          *excelize.File    `json:"-"` // ignore in JSON marshaling
	FirstRun          bool              `json:"firstRun"`
}
