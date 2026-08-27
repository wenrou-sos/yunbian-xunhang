package domain

import "time"

type WeatherKind string

const (
	WeatherHeavyRain WeatherKind = "heavy_rain"
	WeatherFrost     WeatherKind = "frost"
	WeatherHeat      WeatherKind = "heat"
	WeatherStale     WeatherKind = "stale_data"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

type WeatherEvent struct {
	Metadata
	FarmID     ID          `json:"farm_id"`
	FieldIDs   []ID        `json:"field_ids"`
	Kind       WeatherKind `json:"kind"`
	Severity   Severity    `json:"severity"`
	SourceKey  string      `json:"source_key"`
	StartsAt   time.Time   `json:"starts_at"`
	EndsAt     time.Time   `json:"ends_at"`
	ObservedAt time.Time   `json:"observed_at"`
	RainfallMM float64     `json:"rainfall_mm,omitempty"`
	ResolvedAt *time.Time  `json:"resolved_at,omitempty"`
}

func NewWeatherEvent(farmID ID, fields []ID, kind WeatherKind, severity Severity, source string, start, end, observed, now time.Time) (WeatherEvent, error) {
	if farmID.Empty() {
		return WeatherEvent{}, NewError(CodeInvalid, "天气事件农场不能为空")
	}
	if kind != WeatherHeavyRain && kind != WeatherFrost && kind != WeatherHeat && kind != WeatherStale {
		return WeatherEvent{}, NewError(CodeInvalid, "天气事件类型无效")
	}
	if severity != SeverityInfo && severity != SeverityWarning && severity != SeverityCritical {
		return WeatherEvent{}, NewError(CodeInvalid, "天气严重度无效")
	}
	source, err := CleanText(source, 6, 160, "天气来源键")
	if err != nil {
		return WeatherEvent{}, err
	}
	if !end.After(start) || end.Sub(start) > 14*24*time.Hour {
		return WeatherEvent{}, NewError(CodeInvalid, "天气事件时间窗口无效")
	}
	if observed.After(now.Add(10 * time.Minute)) {
		return WeatherEvent{}, NewError(CodeInvalid, "天气观测时间过度超前")
	}
	return WeatherEvent{Metadata: NewMetadata("weather", now), FarmID: farmID, FieldIDs: append([]ID(nil), fields...), Kind: kind, Severity: severity, SourceKey: source, StartsAt: start.UTC(), EndsAt: end.UTC(), ObservedAt: observed.UTC()}, nil
}

func (e WeatherEvent) ActiveAt(now time.Time) bool {
	return e.ResolvedAt == nil && !now.Before(e.StartsAt) && now.Before(e.EndsAt)
}
func (e WeatherEvent) Covers(fieldID ID) bool {
	if len(e.FieldIDs) == 0 {
		return true
	}
	for _, id := range e.FieldIDs {
		if id == fieldID {
			return true
		}
	}
	return false
}
func (e *WeatherEvent) Resolve(now time.Time) error {
	if e.ResolvedAt != nil {
		return NewError(CodeInvalidState, "天气事件已经解除")
	}
	at := now.UTC()
	e.ResolvedAt = &at
	e.Touch(now)
	return nil
}

func WeatherBlocks(parameters IrrigationParameters, event WeatherEvent, now time.Time) bool {
	if !event.ActiveAt(now) {
		return false
	}
	switch event.Kind {
	case WeatherHeavyRain:
		return parameters.Weather.PauseOnHeavyRain && (event.Severity == SeverityCritical || event.RainfallMM >= parameters.Weather.RainThresholdMM)
	case WeatherFrost:
		return parameters.Weather.PauseOnFrost && event.Severity != SeverityInfo
	case WeatherStale:
		return true
	default:
		return false
	}
}
