package template

import (
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/calendar"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/report_data_object"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/report_link"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/report_template"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/report_variable"
	attributedatatype "github.com/smarbltech/smartreg-monolith-go/core/domain/models/types/attribute_data_type"
	"github.com/smarbltech/smartreg-monolith-go/core/pkg/cimap"
)

type ReportTemplateExecution struct {
	ReportTemplateList []report_template.ReportTemplate `json:"reportTemplateList"`
	// TODO: ReportTemplateDrillDownInfo map[int]drilldowninfo.DrillDownInfo                    `json:"reportTemplateDrillDownInfoMap"`
	ReportDataObjectList    []report_data_object.ReportDataObject                                 `json:"reportDataObjectList"`
	DataObjectNameToIDMap   cimap.CaseInsensitiveMap[int]                                         `json:"dataObjectNameToIdMap"`
	AttributeMapCache       map[int]cimap.CaseInsensitiveMap[attributedatatype.AttributeDataType] `json:"attributeMapCache"`
	ReportLinkList          []report_link.ReportLink                                              `json:"reportLinkList"`
	ReportCalendarInfo      calendar.Calendar                                                     `json:"reportCalendarInfo"`
	ReportName              string                                                                `json:"reportName"`
	ReportVariableList      []report_variable.ReportVariable                                      `json:"reportVariableList"`
	ReportVariableExecution ReportVariableExecution                                               `json:"reportVariableExecution"`
	LinkedReportNameToIDMap map[string]int                                                        `json:"linkedReportNameToIdMap"`
}
