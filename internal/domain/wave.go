package domain

import "time"

type WaveStatus string

const (
	WavePending   WaveStatus = "pending"
	WaveRunning   WaveStatus = "running"
	WaveObserving WaveStatus = "observing"
	WaveSucceeded WaveStatus = "succeeded"
	WaveFailed    WaveStatus = "failed"
	WaveCancelled WaveStatus = "cancelled"
)

type Wave struct {
	Number             int        `json:"number"`
	Status             WaveStatus `json:"status"`
	DeviceIDs          []ID       `json:"device_ids"`
	MaxFailureRate     float64    `json:"max_failure_rate"`
	ObservationSeconds int        `json:"observation_seconds"`
	Succeeded          int        `json:"succeeded"`
	Failed             int        `json:"failed"`
	Pending            int        `json:"pending"`
	StartedAt          *time.Time `json:"started_at,omitempty"`
	ObservedAt         *time.Time `json:"observed_at,omitempty"`
}

func (w Wave) FailureRate() float64 {
	total := w.Succeeded + w.Failed
	if total == 0 {
		return 0
	}
	return float64(w.Failed) / float64(total)
}

func (w Wave) CanAdvance(now time.Time) error {
	if w.Status != WaveObserving {
		return NewError(CodeInvalidState, "批次尚未进入观察期")
	}
	if w.Pending != 0 {
		return NewError(CodeConflict, "批次仍有未决设备")
	}
	if w.FailureRate() > w.MaxFailureRate {
		return NewError(CodeConflict, "批次失败率超过阈值")
	}
	if w.ObservedAt == nil || now.Before(w.ObservedAt.Add(time.Duration(w.ObservationSeconds)*time.Second)) {
		return NewError(CodeConflict, "批次观察时间尚未结束")
	}
	return nil
}

func ValidateWavePercentages(percentages []int) error {
	if len(percentages) < 1 || len(percentages) > 10 {
		return NewError(CodeInvalid, "发布必须包含 1 到 10 个批次")
	}
	total := 0
	for _, value := range percentages {
		if value <= 0 || value > 100 {
			return NewError(CodeInvalid, "批次比例必须大于 0 且不超过 100")
		}
		total += value
	}
	if total != 100 {
		return NewError(CodeInvalid, "批次比例总和必须为 100")
	}
	return nil
}
