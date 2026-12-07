package clock_test

import (
	"testing"
	"time"

	"github.com/kunalnios44-ctrl/Nordic-financial-infrastructure/pkg/clock"
)

func TestFixedClock_Now(t *testing.T) {
	expected := time.Date(2026, 12, 7, 14, 0, 0, 0, time.UTC)
	clk := clock.FixedClock{Current: expected}

	got := clk.Now()
	if !got.Equal(expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func TestSystemClock_NowUTC(t *testing.T) {
	clk := clock.SystemClock{}
	got := clk.Now()

	if got.Location() != time.UTC {
		t.Fatalf("expected UTC location, got %v", got.Location())
	}
	if got.IsZero() {
		t.Fatal("expected non-zero timestamp")
	}
}
