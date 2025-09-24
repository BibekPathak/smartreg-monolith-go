package excelexecutor

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/smarbltech/smartreg-monolith-go/core/api/models/drilldowninfo"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/engine/template"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
	attributedatatype "github.com/smarbltech/smartreg-monolith-go/core/domain/models/types/attribute_data_type"
	"github.com/smarbltech/smartreg-monolith-go/core/pkg/cimap"
	"github.com/smarbltech/smartreg-monolith-go/core/pkg/csv"
	datetimeformat "github.com/smarbltech/smartreg-monolith-go/core/pkg/datetime_format"
	template_parser "github.com/smarbltech/smartreg-monolith-go/parsers/template"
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

		// TODO: read linked job metadata

		outputDataTable := make(map[string]any)
		dataObjectAttributeMap := reportTemplateExecution.AttributeMapCache
		dataObjectNameToIdMap := reportTemplateExecution.DataObjectNameToIDMap

		sheetMappings := &template.SheetMapping{
			DataObjectNameToIdMap:  dataObjectNameToIdMap,
			DataObjectAttributeMap: dataObjectAttributeMap,
		}
		sheetMappings.ProcessSheet(jobId, dataTable, firstRun)

		// do list mappings
		for recordNum, columns := range dataTable {
			if sheetMappings.ListMapping != nil {
				recordNumber, err := doListDataObjectMapping(jobId, *sheetMappings.ListMapping, recordNum, outputDataTable)
				if err != nil {
					logger.Log.Errorf("could not do list mapping %s: %s", sheet["name"], err)
				}

				// update record count for spreadjs
				var rowCount int
				if sheetRowCount, ok := sheet["rowCount"]; ok {
					rowCount = sheetRowCount.(int)
				} else {
					rowCount = 100 // min records in sheet
				}

				if rowCount < int(recordNumber) {
					sheet["rowCount"] = recordNumber + 100
				}
			}

			// if record is not present in outputDataTable then add it
			if outputCols, ok := outputDataTable[recordNum].(map[string]any); !ok {
				outputDataTable[recordNum] = columns
			} else {
				// iterate through all cols in original data table
				for origColNum, origColAttrs := range columns.(map[string]any) {
					// if col is present in outputCols (i.e, generated) then copy over everything except value to the output data table
					if outputColAttrs, ok := outputCols[origColNum].(map[string]any); ok {
						for attrKey, attrVal := range origColAttrs.(map[string]any) {
							if !strings.EqualFold(attrKey, "value") {
								outputColAttrs[attrKey] = attrVal
							}
						}
					} else {
						// else copy everything
						outputCols[origColNum] = origColAttrs
					}
				}
			}
		}

		// do variable mappings
		if len(sheetMappings.VariableMappings) > 0 {
			doAllVariableMappings(jobId, reportTemplateExecution, sheetMappings.VariableMappings)

			// write to outputDataTable
			for _, variableMapping := range sheetMappings.VariableMappings {
				columns, ok := outputDataTable[variableMapping.RowNum].(map[string]any)
				if !ok {
					logger.Log.Errorf("could not find columns for row %s in output data table", variableMapping.RowNum)
				}

				colAttrs, ok := columns[variableMapping.ColumnNum].(map[string]any)
				if !ok {
					logger.Log.Errorf("could not find col attributes for col %s in row %s", variableMapping.ColumnNum, variableMapping.RowNum)
				}

				if variableMapping.Value != nil {
					colAttrs["value"] = variableMapping.Value
				} else {
					if variableMapping.DefaultValue != nil {
						defaultValue := variableMapping.DefaultValue
						switch defaultValue.DataType {
						case template_parser.DECIMAL:
						case template_parser.INTEGER:
							bigFloat, ok := big.NewFloat(0).SetString(defaultValue.DefaultValue)
							if !ok {
								colAttrs["value"] = big.NewFloat(0)
							}
							colAttrs["value"] = bigFloat
						case template_parser.STRING:
						default:
							colAttrs["value"] = defaultValue.DefaultValue
						}
					} else if variableMapping.ExpectedOutputDataType != nil && *variableMapping.ExpectedOutputDataType == attributedatatype.DECIMAL {
						colAttrs["value"] = 0
					} else {
						delete(colAttrs, "value")
					}
				}

			}
		}

		// TODO: do lookup mappings

		// TODO: do pickFirst mappings

		// TODO: do formula data object mappings

		// update sheet data to outputDataTable
		data["dataTable"] = outputDataTable
	}

}

func doListDataObjectMapping(jobId int, listMapping template.ListReportTemplateMapping, recordNum string, outputDataTable map[string]any) (int64, error) {
	records, err := getDataObjectDataRecords(jobId, *listMapping.DataObjectId, nil)
	if err != nil {
		return 0, fmt.Errorf("could not get data object records: %w", err)
	}

	recordNumber, err := strconv.ParseInt(recordNum, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("could not parse %s into an integer: %w", recordNum, err)
	}

	// if no records are returned then put a blank row
	if len(records) == 0 {
		outputCols := make(map[string]any)

		for _, colNumberList := range listMapping.DataObjectColumnMap {
			for _, colNum := range colNumberList {
				colData := make(map[string]string)

				colData["value"] = ""

				if listMapping.ColumnStyleMap != nil {
					if style, ok := listMapping.ColumnStyleMap[colNum]; ok && style != "" {
						colData["style"] = style
					}
				}

				if tag, ok := listMapping.ColumnExprMap[colNum]; ok {
					colData["tag"] = tag
				}

				outputCols[colNum] = colData
			}
		}

		outputDataTable[recordNum] = outputCols
		recordNumber++

		return recordNumber, nil
	}

	// add records to excel
	for _, record := range records {
		outputCols := make(map[string]any)

		for colName, colNumList := range listMapping.DataObjectColumnMap {
			for _, colNum := range colNumList {
				colData := make(map[string]any)
				// TODO: make records a cimap to avoid two if statements
				if colVal, ok := record[colName]; ok {
					colData[colNum] = convertToType(colVal)
				} else if colVal, ok := record[strings.ToLower(colName)]; ok {
					colData[colNum] = convertToType(colVal)
				}

				if listMapping.ColumnStyleMap != nil {
					if style, ok := listMapping.ColumnStyleMap[colNum]; ok && style != "" {
						colData["style"] = style
					}
				}

				if tag, ok := listMapping.ColumnExprMap[colNum]; ok {
					colData["tag"] = tag
				}

				outputCols[colNum] = colData
			}
		}
		outputDataTable[fmt.Sprintf("%d", recordNumber)] = outputCols
		recordNumber++
	}
	return recordNumber, nil
}

func convertToType(value string) interface{} {
	if isDouble(value) {
		if f, err := strconv.ParseFloat(value, 64); err == nil {
			return f
		}
	}
	if isLong(value) {
		if i, err := strconv.ParseInt(value, 10, 64); err == nil {
			return i
		}
	}
	return value
}

func isDouble(value string) bool {
	if value == "" {
		return false
	}
	return regexp.MustCompile(`^-?\d+(\.\d+)?$`).MatchString(value)
}

func isLong(value string) bool {
	if value == "" {
		return false
	}
	return regexp.MustCompile(`^-?\d+$`).MatchString(value)
}

func doAllVariableMappings(jobId int, reportTemplateExecution *template.ReportTemplateExecution, variableMappings []*template.ReportVariableMapping) {
	// TODO: do linked report variable mappings

	// do current report variable mappings
	currentVariableMappings := make([]*template.ReportVariableMapping, 0)
	for _, rvm := range variableMappings {
		if rvm.ReportName == "" {
			currentVariableMappings = append(currentVariableMappings, rvm)
		}
	}

	outputValueMap := getVariableOutput(jobId)
	if outputValueMap != nil {
		for _, variableMapping := range currentVariableMappings {
			if variableOutput, ok := outputValueMap.Get(variableMapping.VariableName); ok {
				switch *variableMapping.TemplateDataType {
				case template_parser.VARIABLE_BASELINE:
					variableMapping.Value = variableOutput.BaseLineOutputValue
				case template_parser.VARIABLE_BASELINE_QUARTER:
					variableMapping.Value = variableOutput.QtrBaseLineOutputValue
				case template_parser.VARIABLE_BASELINE_YEAR:
					variableMapping.Value = variableOutput.YrBaseLineOutputValue
				default:
					variableMapping.Value = variableOutput.OutputValue
				}

				variableMapping.ExpectedOutputDataType = (*attributedatatype.AttributeDataType)(&variableOutput.OutputDataType)
			}
		}
	}
}

// func doAllLookupMappings(jobId int, reportTemplateExecution *template.ReportTemplateExecution, lookupMappings []*template.LookupReportTemplateMapping) {
// 	for dataObjectId, dataObjectLookups := range lookupMappings {

// 	}
// }

func getDataRecords(jobId, dataObjectId int, jobBussDt datetimeformat.DateSpaceTime, templateDataType template_parser.TemplateDataType, filters []*drilldowninfo.DrillDownInfoFilter) {
	// TODO: check if data object is in linked report or current report

	switch templateDataType {
	case template_parser.BOTH, template_parser.BOTH_QUARTER, template_parser.BOTH_YEAR:
		// records := make([]map[string]string, 0)
	case template_parser.BASELINE:

	case template_parser.BASELINE_YEAR:

	case template_parser.BASELINE_QUARTER:

	default:

	}
}

func getDataObjectDataRecords(jobId, dataObjectId int, filters []*drilldowninfo.DrillDownInfoFilter) ([]map[string]string, error) {
	// TODO: get data object header from storage
	headers := getDataObjectHeader(jobId, dataObjectId)
	// TODO: get data object data from storage
	records, err := getDataObjectData(jobId, dataObjectId, headers)
	if err != nil {
		return nil, fmt.Errorf("could not get data object data: %w", err)
	}

	if len(filters) == 0 {
		return records, nil
	}

	filteredRecords := make([]map[string]string, 0)
	for _, record := range records {
		candidate := true
		// check if the current row passes all the filters
		for _, filter := range filters {
			if value, ok := record[filter.Key]; ok {
				if filter.Operator == "=" && !strings.EqualFold(filter.Value, value) {
					candidate = false
				} else if filter.Operator == "!=" && strings.EqualFold(filter.Value, value) {
					candidate = false
				}
			} else {
				candidate = false
			}
		}

		if candidate {
			filteredRecords = append(filteredRecords, record)
		}
	}

	return filteredRecords, nil
}

func getDataObjectHeader(jobId, dataObjectId int) []string {
	f, _ := os.Open(fmt.Sprintf("../../../../test/resources/job_job-%d_dataobject-%d.csv", jobId, dataObjectId))
	defer f.Close()

	b, _ := io.ReadAll(f)
	return strings.Split(string(b), ",")
}

func getDataObjectData(jobId, dataObjectId int, headers []string) ([]map[string]string, error) {
	f, _ := os.Open(fmt.Sprintf("../../../../test/resources/job_job-%d_dataobject-%d.csv", jobId, dataObjectId))
	defer f.Close()

	b, _ := io.ReadAll(f)
	data, err := csv.ReadCSVWithHeaders(string(b), headers)
	if err != nil {
		return nil, fmt.Errorf("could not read data object %d data: %w", dataObjectId, err)
	}

	return data, nil
}

func getVariableOutput(jobId int) *cimap.CaseInsensitiveMap[template.ReportVariableOutput] {
	f, _ := os.Open(fmt.Sprintf("../../../../test/resources/job_job-%d_variable_output.json", jobId))
	defer f.Close()

	b, _ := io.ReadAll(f)

	var output cimap.CaseInsensitiveMap[template.ReportVariableOutput]
	json.Unmarshal(b, &output)

	return &output
}
