package domain

import "time"

type WaterUsage struct {
	Metadata
	FarmID        ID        `json:"farm_id"`
	FieldID       ID        `json:"field_id"`
	ScheduleRunID ID        `json:"schedule_run_id,omitempty"`
	DeviceID      ID        `json:"device_id"`
	LocalDate     string    `json:"local_date"`
	Liters        float64   `json:"liters"`
	AreaMu        float64   `json:"area_mu"`
	RecordedAt    time.Time `json:"recorded_at"`
}

func (u WaterUsage) MatchesDeviceDay(deviceID ID, localDate string) bool {
	return u.DeviceID == deviceID && u.LocalDate == localDate
}

// AddFlow 将同一设备同一自然日的后续有效流量读数累加到当日聚合总量中。
// 调用方须先用 MatchesDeviceDay 确认该记录属于同一设备同一自然日，以保持
// 不同设备、地块或日期的记录相互隔离；重复序号的观测在入库前已被去重，因此不会重复累加。
func (u *WaterUsage) AddFlow(liters float64, now time.Time) {
	u.Liters += liters
	u.RecordedAt = now.UTC()
	u.Touch(now)
}

type BudgetDecision struct {
	Allowed         bool    `json:"allowed"`
	LimitLiters     float64 `json:"limit_liters"`
	ConsumedLiters  float64 `json:"consumed_liters"`
	RequestedLiters float64 `json:"requested_liters"`
	RemainingLiters float64 `json:"remaining_liters"`
	Reason          string  `json:"reason,omitempty"`
}

func NewWaterUsage(
	farmID ID,
	fieldID ID,
	deviceID ID,
	localDate string,
	liters float64,
	areaMu float64,
	now time.Time,
) (WaterUsage, error) {
	if farmID.Empty() || fieldID.Empty() || deviceID.Empty() {
		return WaterUsage{}, NewError(CodeInvalid, "用水记录关联标识不能为空")
	}
	if _, err := time.Parse("2006-01-02", localDate); err != nil {
		return WaterUsage{}, NewError(CodeInvalid, "用水记录本地日期无效")
	}
	if liters <= 0 || liters > 100000000 {
		return WaterUsage{}, NewError(CodeInvalid, "用水量必须大于零且处于安全范围")
	}
	if areaMu <= 0 || areaMu > 100000 {
		return WaterUsage{}, NewError(CodeInvalid, "用水记录地块面积无效")
	}
	return WaterUsage{
		Metadata:   NewMetadata("water", now),
		FarmID:     farmID,
		FieldID:    fieldID,
		DeviceID:   deviceID,
		LocalDate:  localDate,
		Liters:     liters,
		AreaMu:     areaMu,
		RecordedAt: now.UTC(),
	}, nil
}

func EvaluateWaterBudget(areaMu float64, limitPerMu float64, consumed float64, requested float64) BudgetDecision {
	limit := areaMu * limitPerMu
	remaining := limit - consumed
	if remaining < 0 {
		remaining = 0
	}
	decision := BudgetDecision{
		Allowed:         true,
		LimitLiters:     limit,
		ConsumedLiters:  consumed,
		RequestedLiters: requested,
		RemainingLiters: remaining,
	}
	if areaMu <= 0 || limitPerMu <= 0 {
		decision.Allowed = false
		decision.Reason = "地块面积或用水上限无效"
		return decision
	}
	if requested <= 0 {
		decision.Allowed = false
		decision.Reason = "请求用水量必须大于零"
		return decision
	}
	if consumed >= limit {
		decision.Allowed = false
		decision.Reason = "地块当日用水已经达到上限"
		return decision
	}
	if consumed+requested > limit {
		decision.Allowed = false
		decision.Reason = "本次执行将超过地块当日用水上限"
		return decision
	}
	decision.RemainingLiters = limit - consumed - requested
	return decision
}

func SumWaterUsage(records []WaterUsage, fieldID ID, localDate string) float64 {
	total := 0.0
	for _, record := range records {
		if record.FieldID == fieldID && record.LocalDate == localDate {
			total += record.Liters
		}
	}
	return total
}
