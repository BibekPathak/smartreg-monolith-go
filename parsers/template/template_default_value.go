package template

import "fmt"

type TemplateDefaultValue struct {
	DefaultValue string
	DataType     TemplateDefaultValueDataType
}

func (t *TemplateDefaultValue) String() string {
	return fmt.Sprintf("[TemplateDefaultValue: defaultValue(%s, %s)]", t.DefaultValue, t.DataType)
}
