package domain

import (
	"math"
	"time"
)

type WavePolicy struct {
	Percentages        []int   `json:"percentages"`
	MaxFailureRate     float64 `json:"max_failure_rate"`
	ObservationSeconds int     `json:"observation_seconds"`
}

func (p WavePolicy) Validate() error {
	if err := ValidateWavePercentages(p.Percentages); err != nil {
		return err
	}
	if p.MaxFailureRate < 0 || p.MaxFailureRate > 1 {
		return NewError(CodeInvalid, "最大失败率必须在 0 到 1 之间")
	}
	if p.ObservationSeconds < 10 || p.ObservationSeconds > 86400 {
		return NewError(CodeInvalid, "观察时间必须在 10 秒到 24 小时之间")
	}
	return nil
}

func PlanWaves(devices []Device, policy WavePolicy) ([]Wave, []RolloutTarget, error) {
	if len(devices) == 0 {
		return nil, nil, NewError(CodeInvalid, "没有可发布设备")
	}
	if err := policy.Validate(); err != nil {
		return nil, nil, err
	}
	remaining := len(devices)
	offset := 0
	waves := make([]Wave, 0, len(policy.Percentages))
	targets := make([]RolloutTarget, 0, len(devices))
	for index, percentage := range policy.Percentages {
		count := int(math.Round(float64(len(devices)) * float64(percentage) / 100))
		if count < 1 {
			count = 1
		}
		if index == len(policy.Percentages)-1 || count > remaining {
			count = remaining
		}
		wave := Wave{Number: index + 1, Status: WavePending, MaxFailureRate: policy.MaxFailureRate, ObservationSeconds: policy.ObservationSeconds, Pending: count}
		for _, device := range devices[offset : offset+count] {
			wave.DeviceIDs = append(wave.DeviceIDs, device.ID)
			targets = append(targets, RolloutTarget{DeviceID: device.ID, FieldID: device.FieldID, PreviousVersionID: device.AppliedVersionID, WaveNumber: wave.Number})
		}
		waves = append(waves, wave)
		offset += count
		remaining -= count
		if remaining == 0 {
			break
		}
	}
	return waves, targets, nil
}

func MarkWaveObservation(wave *Wave, now time.Time) error {
	if wave.Status != WaveRunning {
		return NewError(CodeInvalidState, "只有运行中批次可以进入观察期")
	}
	if wave.Pending != 0 {
		return NewError(CodeConflict, "批次仍有未决设备")
	}
	at := now.UTC()
	wave.Status = WaveObserving
	wave.ObservedAt = &at
	return nil
}
