package domain

import "time"

type AlertStatus string

const (
	AlertOpen         AlertStatus = "open"
	AlertAcknowledged AlertStatus = "acknowledged"
	AlertResolved     AlertStatus = "resolved"
)

type Alert struct {
	Metadata
	FarmID         ID          `json:"farm_id"`
	FieldID        ID          `json:"field_id,omitempty"`
	DeviceID       ID          `json:"device_id,omitempty"`
	Kind           string      `json:"kind"`
	Severity       Severity    `json:"severity"`
	Status         AlertStatus `json:"status"`
	Title          string      `json:"title"`
	Message        string      `json:"message"`
	SourceID       ID          `json:"source_id,omitempty"`
	AcknowledgedBy string      `json:"acknowledged_by,omitempty"`
	AcknowledgedAt *time.Time  `json:"acknowledged_at,omitempty"`
	ResolvedAt     *time.Time  `json:"resolved_at,omitempty"`
}

func NewAlert(farmID ID, fieldID ID, deviceID ID, kind string, severity Severity, title string, message string, now time.Time) (Alert, error) {
	if farmID.Empty() {
		return Alert{}, NewError(CodeInvalid, "告警农场不能为空")
	}
	var err error
	kind, err = CleanText(kind, 2, 60, "告警类型")
	if err != nil {
		return Alert{}, err
	}
	title, err = CleanText(title, 2, 80, "告警标题")
	if err != nil {
		return Alert{}, err
	}
	message, err = CleanText(message, 4, 300, "告警内容")
	if err != nil {
		return Alert{}, err
	}
	if severity != SeverityInfo && severity != SeverityWarning && severity != SeverityCritical {
		return Alert{}, NewError(CodeInvalid, "告警严重度无效")
	}
	return Alert{
		Metadata: NewMetadata("alert", now),
		FarmID:   farmID,
		FieldID:  fieldID,
		DeviceID: deviceID,
		Kind:     kind,
		Severity: severity,
		Status:   AlertOpen,
		Title:    title,
		Message:  message,
	}, nil
}

func (a *Alert) Acknowledge(actor string, now time.Time) error {
	if a.Status != AlertOpen {
		return NewError(CodeInvalidState, "只有待处理告警可以确认")
	}
	clean, err := CleanText(actor, 2, 80, "处理人")
	if err != nil {
		return err
	}
	at := now.UTC()
	a.Status = AlertAcknowledged
	a.AcknowledgedBy = clean
	a.AcknowledgedAt = &at
	a.Touch(now)
	return nil
}

func (a *Alert) Resolve(now time.Time) error {
	if a.Status != AlertOpen && a.Status != AlertAcknowledged {
		return NewError(CodeInvalidState, "当前告警不能解决")
	}
	at := now.UTC()
	a.Status = AlertResolved
	a.ResolvedAt = &at
	a.Touch(now)
	return nil
}

func AlertsFromObservation(observation SensorObservation, parameters *IrrigationParameters, now time.Time) []Alert {
	var alerts []Alert
	if observation.BatteryPercent < 10 {
		alert, _ := NewAlert(observation.FarmID, observation.FieldID, observation.DeviceID, "low_battery", SeverityWarning, "设备电量过低", "传感器电量低于百分之十，请安排现场维护", now)
		alert.SourceID = observation.ID
		alerts = append(alerts, alert)
	}
	if parameters != nil && observation.IndicatesSaturatedSoil(*parameters) && observation.FlowLiters > 0 {
		alert, _ := NewAlert(observation.FarmID, observation.FieldID, observation.DeviceID, "unexpected_flow", SeverityCritical, "高湿状态仍有水流", "土壤已达到湿度上限，但设备仍报告灌溉流量", now)
		alert.SourceID = observation.ID
		alerts = append(alerts, alert)
	}
	if observation.Quality == QualitySuspect {
		alert, _ := NewAlert(observation.FarmID, observation.FieldID, observation.DeviceID, "observation_quality", SeverityWarning, "传感器数据质量下降", observation.QualityReasons[0], now)
		alert.SourceID = observation.ID
		alerts = append(alerts, alert)
	}
	return alerts
}
