package csv

import (
	"encoding/csv"
	"fmt"
	"strings"
)

func ReadCSVWithHeaders(s string, headers []string) ([]map[string]string, error) {

	r := csv.NewReader(strings.NewReader(s))
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("could not read csv data: %w", err)
	}

	data := make([]map[string]string, len(records))

	for recordNum, record := range records {
		data[recordNum] = make(map[string]string)
		for i, colName := range headers {
			data[recordNum][colName] = record[i]
		}
	}

	return data, nil
}
