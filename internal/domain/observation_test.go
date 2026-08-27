package domain

import (
	"testing"
	"time"
)

func TestObservationMarksLowBatterySuspect(t *testing.T) {
	now := time.Date(2026, 5, 1, 8, 0, 0, 0, time.UTC)
	value, err := NewObservation(NewID("farm"), NewID("field"), NewID("dev"), 1, now, now, 30, 18, 5, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if value.Quality != QualitySuspect {
		t.Fatalf("quality=%s", value.Quality)
	}
	alerts := AlertsFromObservation(value, nil, now)
	if len(alerts) < 1 || alerts[0].Kind != "low_battery" {
		t.Fatalf("alerts=%v", alerts)
	}
}
func TestObservationRejectsPhysicalRange(t *testing.T) {
	now := time.Now()
	if _, err := NewObservation(NewID("farm"), NewID("field"), NewID("dev"), 1, now, now, 130, 18, 60, 0, 0); err == nil {
		t.Fatal("超范围湿度应失败")
	}
}
