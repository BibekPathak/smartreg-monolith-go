package drilldowninfo

type DrillDownInfoFilter struct {
	Key      string         `json:"key,omitempty"`
	ValueRef map[string]any `json:"valueRef,omitempty"`
	Value    string         `json:"value,omitempty"`
	Operator string         `json:"operator,omitempty"`
}
