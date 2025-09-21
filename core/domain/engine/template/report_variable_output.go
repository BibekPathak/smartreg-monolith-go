package template

type ReportVariableOutput struct {
	ReportVariableId                        int                          `json:"reportVariableId"`
	ReportVariableName                      string                       `json:"reportVariableName"`
	OutputType                              ReportVariableOutputType     `json:"outputType"`
	OutputDataType                          ReportVariableOutputDataType `json:"outputDataType"`
	OutputValue                             any                          `json:"outputValue"`
	BaseLineOutputValue                     any                          `json:"baseLineOutputValue"`
	QtrBaseLineOutputValue                  any                          `json:"qtrBaseLineOutputValue"`
	YrBaseLineOutputValue                   any                          `json:"yrBaseLineOutputValue"`
	TemplateExpressionIdList                []string                     `json:"templateExpressionIdList"`
	VariableNameList                        []string                     `json:"variableNameList"`
	BaseLineExprTemplateExpressionIdList    []string                     `json:"baseLineExprTemplateExpressionIdList"`
	BaseLineExprVariableNameList            []string                     `json:"baseLineExprVariableNameList"`
	QtrBaseLineExprTemplateExpressionIdList []string                     `json:"qtrBaseLineExprTemplateExpressionIdList"`
	QtrBaseLineExprVariableNameList         []string                     `json:"qtrBaseLineExprVariableNameList"`
	YrBaseLineExprTemplateExpressionIdList  []string                     `json:"yrBaseLineExprTemplateExpressionIdList"`
	YrBaseLineExprVariableNameList          []string                     `json:"yrBaseLineExprVariableNameList"`
}
