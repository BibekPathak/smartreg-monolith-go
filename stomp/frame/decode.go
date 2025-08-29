package frame

import (
	"strings"
)

var (
	replacerForEncodeValue = strings.NewReplacer(
		"\\", "\\\\",
		"\n", "\\n",
		":", "\\c",
	)
	replacerForUnencodeValue = strings.NewReplacer(
		"\\n", "\n",
		"\\c", ":",
		"\\\\", "\\",
	)
)

func bytesToString(b []byte) string {
	return string(b)
}

// TODO: return error if invalid sequences found (eg "\t")
func decodeValue(b []byte) (string, error) {
	s := replacerForUnencodeValue.Replace(bytesToString(b))
	return s, nil
}
