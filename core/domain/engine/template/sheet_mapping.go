package template

import (
	"fmt"
	"strings"

	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
	attributedatatype "github.com/smarbltech/smartreg-monolith-go/core/domain/models/types/attribute_data_type"
	"github.com/smarbltech/smartreg-monolith-go/core/pkg/cimap"
	stringutils "github.com/smarbltech/smartreg-monolith-go/core/pkg/string_utils"
	"github.com/smarbltech/smartreg-monolith-go/parsers/template"
)

type SheetMapping struct {
	DataObjectNameToIdMap     cimap.CaseInsensitiveMap[int]
	DataObjectAttributeMap    map[int]cimap.CaseInsensitiveMap[attributedatatype.AttributeDataType]
	VariableMappings          []*ReportVariableMapping
	LookupMappings            map[int][]*LookupReportTemplateMapping    // dataobjectId -> []lookupMapping
	PickFirstMappings         map[int][]*PickFirstReportTemplateMapping // dataObjectId -> []pickFirstMapping
	FormulaDataObjectMappings []*FormulaReportTemplateMapping
	ListMapping               *ListReportTemplateMapping
}

func (s *SheetMapping) ProcessSheet(jobId int, dataTable map[string]any, firstRun bool) {
	for recordNum, columns := range dataTable {
		columns := columns.(map[string]any)

		for columnNum, columnAttrs := range columns {
			columnAttrs := columnAttrs.(map[string]any)

			var colVal any
			if firstRun {
				colVal = columnAttrs["value"]
			} else {
				colVal = columnAttrs["tag"]
			}
			// if no value in cell then skip processing
			if colVal == nil {
				continue
			}

			style, ok := columnAttrs["style"].(string)
			if !ok {
				style = ""
			}

			if val, ok := colVal.(string); ok {
				expr := strings.TrimSpace(val)

				if s.processExpression(jobId, recordNum, columnNum, expr, style) {
					columnAttrs["tag"] = expr
				} else if s.checkPotentialExpression(expr) {
					columnAttrs["tag"] = expr
				}
			}
		}
	}
}

func (s *SheetMapping) processExpression(jobId int, recordNum, colNum, expr, style string) bool {
	// TODO: captureStaticMapping

	// check if expression is a formula mapping
	if checkFormulaMapping(expr) {
		formulaMapping, err := s.getFormulaDataObjectMapping(expr, recordNum, colNum)
		if err != nil {
			logger.Log.Warnf("job[%d]: could not parse formula data object mapping at (%s, %s) - %s", jobId, recordNum, colNum, err)
			return false
		}

		formulaMapping.CellStyle = style
		s.FormulaDataObjectMappings = append(s.FormulaDataObjectMappings, formulaMapping)
		return true
	} else {
		// normal cell mapping
		// can be one of - variable, lookup, pickFirst, list

		templateExpression, err := template.ParseTemplateExpression(expr)
		if err != nil {
			logger.Log.Errorf("job[%d]: could not parse template expression %s at (%s, %s) - %s", jobId, expr, recordNum, colNum, err)
			return false
		}

		if templateExpression.TemplateDataType != "" || templateExpression.TemplateDataType == template.VARIABLE || templateExpression.TemplateDataType == template.VARIABLE_BASELINE || templateExpression.TemplateDataType == template.VARIABLE_BASELINE_QUARTER || templateExpression.TemplateDataType == template.VARIABLE_BASELINE_YEAR {
			// variable mapping
			variableMapping := &ReportVariableMapping{
				VariableName:     templateExpression.VariableName,
				TemplateDataType: &templateExpression.TemplateDataType,
				RowNum:           recordNum,
				ColumnNum:        colNum,
			}

			if templateExpression.DefaultValue != nil {
				variableMapping.DefaultValue = templateExpression.DefaultValue
			}

			s.VariableMappings = append(s.VariableMappings, variableMapping)
		} else {
			// template mapping
			dataObjectId, ok := s.DataObjectNameToIdMap.Get(templateExpression.DataObject)
			if !ok {
				logger.Log.Errorf("job[%d]: could not find data object %s among linked data objects", jobId, templateExpression.DataObject)
				return false
			}
			dataObjectAttrs, ok := s.DataObjectAttributeMap[dataObjectId]
			if !ok {
				logger.Log.Errorf("job[%d]: could not find attributes for data object %s (id - %d)", jobId, templateExpression.DataObject, dataObjectId)
			}

			if templateExpression.LookupData {
				// lookup mapping
				lookupMapping := &LookupReportTemplateMapping{
					DataObjectID:     &dataObjectId,
					RowNum:           recordNum,
					ColumnNum:        colNum,
					OutputColumnName: templateExpression.DataObjectColumn,
					FilterValues:     templateExpression.TemplateFilterList,
					TemplateDataType: &templateExpression.TemplateDataType,
					LookBackPeriod:   templateExpression.LookBackPeriod,
				}

				// set expected output type from the attr type of template expression's data object column
				outputDataType, ok := dataObjectAttrs.Get(templateExpression.DataObjectColumn)
				if !ok {
					logger.Log.Errorf("job[%d]: could not find attribute %s in data object %s(id - %d) which is expected in expression at (%s, %s)", jobId, templateExpression.DataObjectColumn, templateExpression.DataObject, dataObjectId, recordNum, colNum)
					return false
				}

				lookupMapping.ExpectedOutputDataType = &outputDataType

				dataObjectLookupMappings := append(s.LookupMappings[dataObjectId], lookupMapping)
				s.LookupMappings[dataObjectId] = dataObjectLookupMappings
			} else if templateExpression.PickFirstValue {
				// pickFirst mapping
				pickFirstMapping := &PickFirstReportTemplateMapping{
					DataObjectID:     &dataObjectId,
					RowNum:           recordNum,
					ColumnNum:        colNum,
					ColumnName:       templateExpression.DataObjectColumn,
					TemplateDataType: &templateExpression.TemplateDataType,
				}

				// set expected output type from the attr type of template expression's data object column
				outputDataType, ok := dataObjectAttrs.Get(templateExpression.DataObjectColumn)
				if !ok {
					logger.Log.Errorf("job[%d]: could not find attribute %s in data object %s(id - %d) which is expected in expression at (%s, %s)", jobId, templateExpression.DataObjectColumn, templateExpression.DataObject, dataObjectId, recordNum, colNum)
					return false
				}

				pickFirstMapping.ExpectedOutputDataType = &outputDataType

				dataObjectPickFirstMappings := append(s.PickFirstMappings[dataObjectId], pickFirstMapping)
				s.PickFirstMappings[dataObjectId] = dataObjectPickFirstMappings
			} else {
				// list mapping
				if s.ListMapping == nil {
					// init the list mapping object and pick values from the first list mapping type
					s.ListMapping = &ListReportTemplateMapping{
						DataObjectId:     &dataObjectId,
						TemplateDataType: templateExpression.TemplateDataType,
						StartRecordNum:   recordNum,
						FilterValues:     templateExpression.TemplateFilterList,
					}
				}

				s.ListMapping.AddDataObjectColumnInfo(templateExpression.DataObject, colNum, style, expr, templateExpression.DefaultValue)

				if templateExpression.SubTotalRequired {
					s.ListMapping.AddDataObjectColumnForSubTotal(templateExpression.DataObjectColumn, colNum)
					if s.ListMapping.SubTotalAfterRows == nil {
						s.ListMapping.SubTotalAfterRows = &templateExpression.SubTotalAfterRows
					}
				}
			}
			return true
		}

	}

	return false
}

func (s *SheetMapping) checkPotentialExpression(expr string) bool {
	if _, err := template.ParseTemplateExpression(expr); err != nil {
		return true
	} else {
		return false
	}
}

// a formula mapping is a combination of excel formulae (=) and template mapping ([])
func checkFormulaMapping(expr string) bool {
	eqFound := false
	opBracketFound := false
	clBracketFound := false

	for _, c := range expr {
		switch c {
		case '=':
			eqFound = true
		case '[':
			opBracketFound = true
		case ']':
			clBracketFound = true
		}
	}
	return eqFound && opBracketFound && clBracketFound

}

func (s *SheetMapping) getFormulaDataObjectMapping(expr, recordNum, colNum string) (*FormulaReportTemplateMapping, error) {
	mappingExprs := stringutils.SubstringsBetween(expr, "[", "]")

	formulaDataObjectMapping := &FormulaReportTemplateMapping{
		RowNum:        recordNum,
		ColumnNum:     colNum,
		FormulaString: expr,
	}

	mappingList := make([]FormulaMappingPart, 0)
	formulaDataObjectMapping.MappingParts = mappingList

	for _, mappingExpr := range mappingExprs {
		templateExpression, err := template.ParseTemplateExpression(mappingExpr)
		if err != nil {
			return nil, fmt.Errorf("could not parse expression %s - %s", mappingExpr, err)
		}

		// check if expression is of a report variable or a direct template mapping
		if templateExpression.TemplateDataType != "" || templateExpression.TemplateDataType == template.VARIABLE || templateExpression.TemplateDataType == template.VARIABLE_BASELINE || templateExpression.TemplateDataType == template.VARIABLE_BASELINE_QUARTER || templateExpression.TemplateDataType == template.VARIABLE_BASELINE_YEAR {
			// variable mapping
			variableMapping := &ReportVariableMapping{
				VariableName:     templateExpression.VariableName,
				TemplateDataType: &templateExpression.TemplateDataType,
				RowNum:           recordNum,
				ColumnNum:        colNum,
			}

			variableMapping.ReportName = templateExpression.ReportName

			if templateExpression.DefaultValue != nil {
				variableMapping.DefaultValue = templateExpression.DefaultValue
			}

			s.VariableMappings = append(s.VariableMappings, variableMapping)

			mappingPart := FormulaMappingPart{
				MappingPartType:       FMPT_VARIABLE,
				ReportVariableMapping: variableMapping,
			}
			mappingList = append(mappingList, mappingPart)
		} else {
			// expression is a direct template mapping
			dataObjectId, ok := s.DataObjectNameToIdMap.Get(templateExpression.DataObject)
			if !ok {
				logger.Log.Errorf("could not find data object %s among linked data objects", templateExpression.DataObject)
				continue
			}
			dataObjectAttrs, ok := s.DataObjectAttributeMap[dataObjectId]
			if !ok {
				logger.Log.Errorf("could not find attributes for data object %s (id - %d)", templateExpression.DataObject, dataObjectId)
			}

			// check if expression is a lookup or pickFirst
			if templateExpression.LookupData {
				lookupMapping := &LookupReportTemplateMapping{
					DataObjectID:     &dataObjectId,
					RowNum:           recordNum,
					ColumnNum:        colNum,
					OutputColumnName: templateExpression.DataObjectColumn,
					FilterValues:     templateExpression.TemplateFilterList,
					TemplateDataType: &templateExpression.TemplateDataType,
					LookBackPeriod:   templateExpression.LookBackPeriod,
				}

				// set expected output type from the attr type of template expression's data object column
				outputDataType, ok := dataObjectAttrs.Get(templateExpression.DataObjectColumn)
				if !ok {
					return nil, fmt.Errorf("could not find attribute %s in data object %s(id - %d) which is expected in expression at (%s, %s)", templateExpression.DataObjectColumn, templateExpression.DataObject, dataObjectId, recordNum, colNum)
				}

				lookupMapping.ExpectedOutputDataType = &outputDataType

				dataObjectLookupMappings := append(s.LookupMappings[dataObjectId], lookupMapping)
				s.LookupMappings[dataObjectId] = dataObjectLookupMappings

				mappingPart := FormulaMappingPart{
					MappingPartType:             FMPT_LOOKUP,
					LookupReportTemplateMapping: lookupMapping,
				}
				mappingList = append(mappingList, mappingPart)
			} else if templateExpression.PickFirstValue {
				// expression is a pickFirst type
				pickFirstMapping := &PickFirstReportTemplateMapping{
					DataObjectID:     &dataObjectId,
					RowNum:           recordNum,
					ColumnNum:        colNum,
					ColumnName:       templateExpression.DataObjectColumn,
					TemplateDataType: &templateExpression.TemplateDataType,
				}

				// set expected output type from the attr type of template expression's data object column
				outputDataType, ok := dataObjectAttrs.Get(templateExpression.DataObjectColumn)
				if !ok {
					return nil, fmt.Errorf("could not find attribute %s in data object %s(id - %d) which is expected in expression at (%s, %s)", templateExpression.DataObjectColumn, templateExpression.DataObject, dataObjectId, recordNum, colNum)
				}

				pickFirstMapping.ExpectedOutputDataType = &outputDataType

				dataObjectPickFirstMappings := append(s.PickFirstMappings[dataObjectId], pickFirstMapping)
				s.PickFirstMappings[dataObjectId] = dataObjectPickFirstMappings

				mappingPart := FormulaMappingPart{
					MappingPartType:                FMPT_PICK_FIRST,
					PickFirstReportTemplateMapping: pickFirstMapping,
				}
				mappingList = append(mappingList, mappingPart)
			}
		}
	}

	formulaDataObjectMapping.MappingParts = mappingList
	return formulaDataObjectMapping, nil
}
