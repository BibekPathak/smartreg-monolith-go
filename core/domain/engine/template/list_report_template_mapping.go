package template

import "github.com/smarbltech/smartreg-monolith-go/parsers/template"

type ListReportTemplateMapping struct {
	DataObjectId        *int                                      `json:"dataObjectId,omitempty"`
	TemplateDataType    template.TemplateDataType                 `json:"templateDataType,omitempty"`
	DataObjectColumnMap map[string][]string                       `json:"dataObjectColumnMap,omitempty"` // data object name -> list of colNum where data object is being used
	ColumnStyleMap      map[string]string                         `json:"columnStyleMap,omitempty"`
	ColumnExprMap       map[string]string                         `json:"columnExprMap,omitempty"` // colNum -> expression in that col
	SubTotalColumnMap   map[string][]string                       `json:"subTotalColumnMap,omitempty"`
	FilterValues        []*template.TemplateFilter                `json:"filterValues,omitempty"`
	StartRecordNum      string                                    `json:"startRecordNum,omitempty"`
	SubTotalAfterRows   *int                                      `json:"subTotalAfterRows,omitempty"`
	DefaultValueMap     map[string]*template.TemplateDefaultValue `json:"defaultValueMap,omitempty"`
}

func (l *ListReportTemplateMapping) AddDataObjectColumnInfo(colName, colNum, style, expr string, defaultValue *template.TemplateDefaultValue) {
	if l.DataObjectColumnMap == nil {
		l.DataObjectColumnMap = make(map[string][]string)
		l.ColumnStyleMap = make(map[string]string)
		l.ColumnExprMap = make(map[string]string)
	}

	dataObjectColumns := append(l.DataObjectColumnMap[colName], colNum)
	l.DataObjectColumnMap[colName] = dataObjectColumns

	if defaultValue != nil {
		l.DefaultValueMap[colName] = defaultValue
	}

	if style != "" {
		l.ColumnStyleMap[colNum] = style
	}

	l.ColumnExprMap[colNum] = expr
}

func (l *ListReportTemplateMapping) AddDataObjectColumnForSubTotal(colName, colNum string) {
	if l.SubTotalColumnMap == nil {
		l.SubTotalColumnMap = make(map[string][]string)
	}

	dataObjectSubTotalList := append(l.SubTotalColumnMap[colName], colNum)
	l.SubTotalColumnMap[colName] = dataObjectSubTotalList
}
