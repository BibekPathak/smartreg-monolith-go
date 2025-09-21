package excelexecutor

import (
	"fmt"
	"strings"

	"github.com/smarbltech/smartreg-monolith-go/core/domain/engine/template"
	template_engine "github.com/smarbltech/smartreg-monolith-go/template-engine/internal/domain/engine/template"
)

const EVAL_VERSION_SHEET_NAME string = "Evaluation Version"
const PIVOT string = "pivot"

type GenerateExcelTemplateArgs struct {
	JobId                   int
	ReportTemplateExecution *template.ReportTemplateExecution
	// ReportTemplate          *report_template.ReportTemplate
	ExcelTemplateData *template_engine.ExcelTemplateData
	// TODO: check and add other args like jobBussDt, jobLinkedDataJson, etc.
}

func GenerateExcelTemplate(args *GenerateExcelTemplateArgs) error {
	reportTemplateMap := args.ExcelTemplateData.ReportTemplateMap
	if reportTemplateMap == nil {
		return fmt.Errorf("job-%d: could not find template map for excel template", args.JobId)
	}

	if sheets, ok := reportTemplateMap["sheets"]; ok {
		sheets, _ := sheets.(map[string]any)

		for sheetName, sheetData := range sheets {
			// skip processing sheets named eval or pivot
			if strings.HasPrefix(sheetName, EVAL_VERSION_SHEET_NAME) || strings.HasPrefix(sheetName, PIVOT) {
				continue
			}

			processSheet(args.JobId, sheetData.(map[string]any), args.ReportTemplateExecution, args.ExcelTemplateData.FirstRun)
		}
	}

	return nil
}

func processSheet(jobId int, sheet map[string]any, reportTemplateExecution *template.ReportTemplateExecution, firstRun bool) {
	if data, ok := sheet["data"]; ok {
		data, _ := data.(map[string]any)

		dataTable := data["dataTable"].(map[string]any)
		fmt.Printf("%+v", dataTable)
	}
}
