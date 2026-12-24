package options

import "time"

// FmtDates — date[] -> строки "2006-01-02".
func FmtDates(ts []time.Time) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.Format(time.DateOnly)
	}
	return out
}

// FmtTimes — timestamp[] -> строки "2006-01-02 15:04:05".
func FmtTimes(ts []time.Time) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.Format(time.DateTime)
	}
	return out
}

// FmtHours — слоты «время суток» -> "15:04:05".
func FmtHours(ts []time.Time) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.Format(time.TimeOnly)
	}
	return out
}

// NonNil — nil-слайс в пустой, чтобы pgx писал '{}' вместо NULL.
func NonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}