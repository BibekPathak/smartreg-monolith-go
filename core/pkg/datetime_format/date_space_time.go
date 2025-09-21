package datetimeformat

import "time"

type DateSpaceTime time.Time

const DateSpaceTimeLayout = "2006-01-02 15:04:05"

func (t *DateSpaceTime) UnmarshalJSON(b []byte) error {
	s := string(b)
	if len(s) < 2 {
		return nil
	}
	// remove quotes
	s = s[1 : len(s)-1]
	parsed, err := time.Parse(DateSpaceTimeLayout, s)
	if err != nil {
		return err
	}
	*t = DateSpaceTime(parsed)
	return nil
}

func (t DateSpaceTime) MarshalJSON() ([]byte, error) {
	return []byte(`"` + time.Time(t).Format(DateSpaceTimeLayout) + `"`), nil
}

func (t DateSpaceTime) ToTime() time.Time {
	return time.Time(t)
}
