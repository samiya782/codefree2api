package lines

import (
	"testing"
	"time"
)

func TestReportTimeUsesPlatformZone(t *testing.T) {
	pst := time.FixedZone("PST", -8*60*60)
	ts := time.Date(2026, 12, 23, 22, 25, 4, 594000000, pst)
	if got := formatTime(ts); got != "2026-12-24 14:25:04.594" {
		t.Fatalf("formatTime = %q", got)
	}
	if got := formatPluginTime(ts); got != "2026-12-24 14:25:4.594" {
		t.Fatalf("formatPluginTime = %q", got)
	}
}
