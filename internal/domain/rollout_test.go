package domain

import (
	"testing"
	"time"
)

func TestPlanWavesAllocatesEveryDevice(t *testing.T) {
	var devices []Device
	for i := 0; i < 12; i++ {
		devices = append(devices, Device{Metadata: Metadata{ID: NewID("dev")}, FieldID: NewID("field")})
	}
	waves, targets, err := PlanWaves(devices, WavePolicy{Percentages: []int{10, 30, 60}, MaxFailureRate: .1, ObservationSeconds: 60})
	if err != nil {
		t.Fatal(err)
	}
	if len(waves) != 3 || len(targets) != 12 {
		t.Fatalf("waves=%d targets=%d", len(waves), len(targets))
	}
	total := 0
	for _, wave := range waves {
		total += len(wave.DeviceIDs)
	}
	if total != 12 {
		t.Fatalf("allocated=%d", total)
	}
}
func TestWaveRequiresObservationWindow(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	wave := Wave{Status: WaveObserving, Succeeded: 4, Pending: 0, ObservationSeconds: 60, MaxFailureRate: .2, ObservedAt: &now}
	if err := wave.CanAdvance(now.Add(59 * time.Second)); err == nil {
		t.Fatal("观察期未结束不应推进")
	}
	if err := wave.CanAdvance(now.Add(60 * time.Second)); err != nil {
		t.Fatal(err)
	}
}
