package template

import (
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/report_variable"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/models/user_input"
)

type ReportVariableExecution struct {
	ReportVariableExecutionOrder []int                                    `json:"reportVariableExecutionOrder"`
	ReportVariableDependencyMap  map[int][]report_variable.ReportVariable `json:"reportVariableDependencyMap"`
	ReportVariableUserInputSet   []user_input.UserInput                   `json:"reportVariableUserInputSet"`
}
