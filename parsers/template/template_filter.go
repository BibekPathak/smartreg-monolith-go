package template

import "fmt"

type TemplateFilter struct {
	Key       string
	Value     string
	ValueList []string
	Operation FilterOperation
}

func (t *TemplateFilter) String() string {
	if len(t.ValueList) > 0 {
		return fmt.Sprintf("[TemplateFilter: %s %s [%v]]", t.Key, t.Operation, t.ValueList)
	}
	return fmt.Sprintf("[TemplateFilter: %s %s %s]", t.Key, t.Operation, t.Value)
}
