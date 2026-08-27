package domain

import (
	"testing"
	"time"
)

func TestHeavyRainBlocksProtectedTemplate(t *testing.T) {
	now := time.Date(2026, 5, 1, 8, 0, 0, 0, time.UTC)
	event, err := NewWeatherEvent(NewID("farm"), nil, WeatherHeavyRain, SeverityWarning, "forecast:test:20260501", now.Add(-time.Hour), now.Add(time.Hour), now.Add(-time.Minute), now)
	if err != nil {
		t.Fatal(err)
	}
	event.RainfallMM = 15
	parameters := validParameters()
	if !WeatherBlocks(parameters, event, now) {
		t.Fatal("强降雨应阻止发布")
	}
	event.RainfallMM = 2
	if WeatherBlocks(parameters, event, now) {
		t.Fatal("低于阈值的普通降雨不应阻止发布")
	}
}
