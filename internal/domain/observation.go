package domain

import "time"

type ObservationQuality string

const (
	QualityGood    ObservationQuality = "good"
	QualitySuspect ObservationQuality = "suspect"
	QualityInvalid ObservationQuality = "invalid"
)

type SensorObservation struct {
	Metadata
	FarmID          ID                 `json:"farm_id"`
	FieldID         ID                 `json:"field_id"`
	DeviceID        ID                 `json:"device_id"`
	Sequence        uint64             `json:"sequence"`
	ObservedAt      time.Time          `json:"observed_at"`
	ReceivedAt      time.Time          `json:"received_at"`
	MoisturePercent float64            `json:"moisture_percent"`
	TemperatureC    float64            `json:"temperature_c"`
	BatteryPercent  float64            `json:"battery_percent"`
	RainfallMM      float64            `json:"rainfall_mm"`
	FlowLiters      float64            `json:"flow_liters"`
	Quality         ObservationQuality `json:"quality"`
	QualityReasons  []string           `json:"quality_reasons,omitempty"`
}

func NewObservation(
	farmID ID,
	fieldID ID,
	deviceID ID,
	sequence uint64,
	observedAt time.Time,
	receivedAt time.Time,
	moisture float64,
	temperature float64,
	battery float64,
	rainfall float64,
	flow float64,
) (SensorObservation, error) {
	if farmID.Empty() || fieldID.Empty() || deviceID.Empty() {
		return SensorObservation{}, NewError(CodeInvalid, "观测关联标识不能为空")
	}
	if sequence == 0 {
		return SensorObservation{}, NewError(CodeInvalid, "观测序号必须大于零")
	}
	if observedAt.After(receivedAt.Add(10 * time.Minute)) {
		return SensorObservation{}, NewError(CodeInvalid, "观测时间过度超前")
	}
	if receivedAt.Sub(observedAt) > 7*24*time.Hour {
		return SensorObservation{}, NewError(CodeInvalid, "观测数据已经过期")
	}
	observation := SensorObservation{
		Metadata:        NewMetadata("obs", receivedAt),
		FarmID:          farmID,
		FieldID:         fieldID,
		DeviceID:        deviceID,
		Sequence:        sequence,
		ObservedAt:      observedAt.UTC(),
		ReceivedAt:      receivedAt.UTC(),
		MoisturePercent: moisture,
		TemperatureC:    temperature,
		BatteryPercent:  battery,
		RainfallMM:      rainfall,
		FlowLiters:      flow,
		Quality:         QualityGood,
	}
	observation.AssessQuality()
	if observation.Quality == QualityInvalid {
		return SensorObservation{}, WithDetail(NewError(CodeInvalid, "传感器读数超出物理范围"), "reason", observation.QualityReasons[0])
	}
	return observation, nil
}

func (o *SensorObservation) AssessQuality() {
	o.Quality = QualityGood
	o.QualityReasons = nil
	if o.MoisturePercent < 0 || o.MoisturePercent > 100 {
		o.Quality = QualityInvalid
		o.QualityReasons = append(o.QualityReasons, "土壤湿度超出 0 到 100 百分比")
	}
	if o.TemperatureC < -60 || o.TemperatureC > 85 {
		o.Quality = QualityInvalid
		o.QualityReasons = append(o.QualityReasons, "温度超出传感器物理范围")
	}
	if o.BatteryPercent < 0 || o.BatteryPercent > 100 {
		o.Quality = QualityInvalid
		o.QualityReasons = append(o.QualityReasons, "电量百分比无效")
	}
	if o.RainfallMM < 0 || o.RainfallMM > 1000 {
		o.Quality = QualityInvalid
		o.QualityReasons = append(o.QualityReasons, "降雨量无效")
	}
	if o.FlowLiters < 0 || o.FlowLiters > 10000000 {
		o.Quality = QualityInvalid
		o.QualityReasons = append(o.QualityReasons, "流量读数无效")
	}
	if o.Quality == QualityInvalid {
		return
	}
	if o.ReceivedAt.Sub(o.ObservedAt) > 30*time.Minute {
		o.Quality = QualitySuspect
		o.QualityReasons = append(o.QualityReasons, "观测延迟超过三十分钟")
	}
	if o.BatteryPercent < 10 {
		o.Quality = QualitySuspect
		o.QualityReasons = append(o.QualityReasons, "设备电量低于百分之十")
	}
}

func (o SensorObservation) IndicatesDrySoil(parameters IrrigationParameters) bool {
	return o.Quality != QualityInvalid && o.MoisturePercent < parameters.MoistureLowPercent
}

func (o SensorObservation) IndicatesSaturatedSoil(parameters IrrigationParameters) bool {
	return o.Quality != QualityInvalid && o.MoisturePercent >= parameters.MoistureHighPercent
}
