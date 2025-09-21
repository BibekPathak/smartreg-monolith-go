package attributedatatype

type AttributeDataType string

const (
	STRING    AttributeDataType = "STR"
	INTEGER   AttributeDataType = "INT"
	LONG      AttributeDataType = "LONG"
	DOUBLE    AttributeDataType = "DBL"
	DECIMAL   AttributeDataType = "DEC"
	DATE      AttributeDataType = "DATE"
	TIMESTAMP AttributeDataType = "TSTMP"
	BOOLEAN   AttributeDataType = "BOOLEAN"
	UNKNOWN   AttributeDataType = "UNKWN"
)
