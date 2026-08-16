package localtime

import "time"

const layout = "2006-01-02 15:04:05"

// ParseInZone parses s as wall time in loc.
func ParseInZone(s string, loc *time.Location) (time.Time, error) {
	return time.ParseInLocation(layout, s, loc)
}
