package domain_test

import (
	"testing"

	"github.com/vikram-towers/hotel-management/internal/reservation/domain"
)

func TestIntervalsOverlap_HalfOpenRule(t *testing.T) {
	d1, _ := domain.ParseDate("2026-12-05")
	d2, _ := domain.ParseDate("2026-12-07")
	d3, _ := domain.ParseDate("2026-12-09")
	d6, _ := domain.ParseDate("2026-12-06")

	// Same-day checkout (Dec 7) and check-in (Dec 7) MUST NOT overlap
	if domain.IntervalsOverlap(d1, d2, d2, d3) {
		t.Fatal("expected adjacent half-open intervals [Dec5,Dec7) and [Dec7,Dec9) not to overlap")
	}

	// Overlapping intervals MUST overlap
	if !domain.IntervalsOverlap(d1, d2, d6, d3) {
		t.Fatal("expected [Dec5,Dec7) and [Dec6,Dec9) to overlap")
	}

	if nights := domain.NightsBetween(d1, d2); nights != 2 {
		t.Fatalf("expected 2 nights, got %d", nights)
	}
}
