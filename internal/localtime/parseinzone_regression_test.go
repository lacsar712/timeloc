package localtime_test

import (
	"testing"
	"time"

	"example.com/timeloc/internal/localtime"
)

// TestParseInZoneRespectsLocation is a regression test for the bug where
// ParseInZone ignored the provided *time.Location and parsed as UTC.
// It covers a named (non-fixed-offset) location as well as DST-free
// fixed-offset zones in both hemispheres, asserting both the wall clock
// in loc and the equivalent UTC instant.
func TestParseInZoneRespectsLocation(t *testing.T) {
	const when = "2024-06-15 12:30:45"

	cases := []struct {
		name   string
		loc    *time.Location
		utcOff int // expected seconds east of UTC for the parsed wall time
	}{
		{"Asia/Shanghai", mustLoadLocation(t, "Asia/Shanghai"), 8 * 3600},
		{"UTC", time.UTC, 0},
		{"US Eastern negative offset", mustLoadLocation(t, "America/New_York"), -4 * 3600}, // EDT in June
		{"FixedZone +0530", time.FixedZone("IST", 5*3600+30*60), 5*3600 + 30*60},
		{"FixedZone -03", time.FixedZone("ART", -3*3600), -3 * 3600},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := localtime.ParseInZone(when, tc.loc)
			if err != nil {
				t.Fatalf("ParseInZone: %v", err)
			}

			// Wall clock must match the input in loc, and Location must be loc.
			if got.Location() != tc.loc {
				t.Fatalf("Location=%v want %v", got.Location(), tc.loc)
			}
			if h, m, s := got.Clock(); h != 12 || m != 30 || s != 45 {
				t.Fatalf("clock in loc=%d:%d:%d want 12:30:45", h, m, s)
			}
			if y, m, d := got.Date(); y != 2024 || m != time.June || d != 15 {
				t.Fatalf("date in loc=%v-%v-%v want 2024-June-15", y, m, d)
			}

			// The UTC instant must reflect the offset: wall time minus offset.
			if _, off := got.Zone(); off != tc.utcOff {
				t.Fatalf("zone offset=%d want %d", off, tc.utcOff)
			}
			wantUTC := time.Date(2024, time.June, 15, 12, 30, 45, 0, time.UTC).Add(-time.Duration(tc.utcOff) * time.Second)
			if !got.Equal(wantUTC) {
				t.Fatalf("UTC instant=%v want %v", got.UTC(), wantUTC)
			}
		})
	}
}

func mustLoadLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("LoadLocation(%q): %v", name, err)
	}
	return loc
}
