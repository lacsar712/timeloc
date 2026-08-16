package localtime_test

import (
	"testing"
	"time"

	"example.com/timeloc/internal/localtime"
)

func TestParseInFixedZone(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	got, err := localtime.ParseInZone("2024-01-02 15:04:05", loc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Location() != loc {
		t.Fatalf("loc=%v want CST", got.Location())
	}
	y, m, d := got.Date()
	if y != 2024 || m != time.January || d != 2 {
		t.Fatalf("date=%v", got)
	}
	h, min, sec := got.Clock()
	if h != 15 || min != 4 || sec != 5 {
		t.Fatalf("clock=%d:%d:%d", h, min, sec)
	}
	if got.UTC().Hour() != 7 {
		t.Fatalf("UTC hour=%d want 7", got.UTC().Hour())
	}
}
