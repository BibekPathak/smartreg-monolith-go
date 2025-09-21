package excelexecutor_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/smarbltech/smartreg-monolith-go/core/domain/engine/template"
	template_engine "github.com/smarbltech/smartreg-monolith-go/template-engine/internal/domain/engine/template"
	excelexecutor "github.com/smarbltech/smartreg-monolith-go/template-engine/internal/executors/template/excel_executor"
)

func TestMain(m *testing.M) {
	m.Run()
}

func TestPreReqs(t *testing.T) {
	reportTemplateExecutionJsonPath := "../../../../test/resources/job_job-5246_metadata_report_template_execution_info.json"

	reportTemplateExecutionFile, err := os.Open(reportTemplateExecutionJsonPath)
	if err != nil {
		t.Fatalf("Failed to open JSON file: %v", err)
	}
	defer reportTemplateExecutionFile.Close()

	var reportExecution template.ReportTemplateExecution
	if err := json.NewDecoder(reportTemplateExecutionFile).Decode(&reportExecution); err != nil {
		t.Fatalf("Failed to decode JSON: %v", err)
	}

	excelTemplateDataJsonPath := "../../../../test/resources/report_templates_report-412_report_template-1005_report_template-1005-v4.json"

	excelTemplateDataFile, err := os.Open(excelTemplateDataJsonPath)
	if err != nil {
		t.Fatalf("Failed to open JSON file: %v", err)
	}
	defer excelTemplateDataFile.Close()

	var reportTemplateMap map[string]any
	if err := json.NewDecoder(excelTemplateDataFile).Decode(&reportTemplateMap); err != nil {
		t.Fatalf("Failed to decode JSON: %v", err)
	}

	variableOutputJsonPath := "../../../../test/resources/job_job-5246_variable_output.json"

	variableOutputFile, err := os.Open(variableOutputJsonPath)
	if err != nil {
		t.Fatalf("Failed to open JSON file: %v", err)
	}
	defer variableOutputFile.Close()

	var variableOutput template.ReportVariableOutput
	if err := json.NewDecoder(variableOutputFile).Decode(&variableOutput); err != nil {
		t.Fatalf("Failed to decode JSON: %v", err)
	}

}

func TestExcelExecutor_GenerateExcelTemplate(t *testing.T) {
	reportTemplateExecutionJsonPath := "../../../../test/resources/job_job-5246_metadata_report_template_execution_info.json"

	reportTemplateExecutionFile, err := os.Open(reportTemplateExecutionJsonPath)
	if err != nil {
		t.Fatalf("Failed to open JSON file: %v", err)
	}
	defer reportTemplateExecutionFile.Close()

	var reportExecution template.ReportTemplateExecution
	if err := json.NewDecoder(reportTemplateExecutionFile).Decode(&reportExecution); err != nil {
		t.Fatalf("Failed to decode JSON: %v", err)
	}

	excelTemplateDataJsonPath := "../../../../test/resources/report_templates_report-412_report_template-1005_report_template-1005-v4.json"

	excelTemplateDataFile, err := os.Open(excelTemplateDataJsonPath)
	if err != nil {
		t.Fatalf("Failed to open JSON file: %v", err)
	}
	defer excelTemplateDataFile.Close()

	var reportTemplateMap map[string]any
	if err := json.NewDecoder(excelTemplateDataFile).Decode(&reportTemplateMap); err != nil {
		t.Fatalf("Failed to decode JSON: %v", err)
	}
	excelTemplateData := template_engine.ExcelTemplateData{
		ExcelTemplateType: template_engine.EXCEL,
		ReportTemplateMap: reportTemplateMap,
		FirstRun:          true,
	}

	variableOutputJsonPath := "../../../../test/resources/job_job-5246_variable_output.json"

	variableOutputFile, err := os.Open(variableOutputJsonPath)
	if err != nil {
		t.Fatalf("Failed to open JSON file: %v", err)
	}
	defer variableOutputFile.Close()

	var variableOutput template.ReportVariableOutput
	if err := json.NewDecoder(variableOutputFile).Decode(&variableOutput); err != nil {
		t.Fatalf("Failed to decode JSON: %v", err)
	}

	err = excelexecutor.GenerateExcelTemplate(&excelexecutor.GenerateExcelTemplateArgs{
		JobId:                   1,
		ReportTemplateExecution: &reportExecution,
		ExcelTemplateData:       &excelTemplateData,
	})
	if err != nil {
		t.Fatalf("Failed to generate excel template: %v", err)
	}
}
