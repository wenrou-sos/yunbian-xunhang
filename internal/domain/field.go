package domain

import (
	"fmt"
	"time"
)

type SoilType string

const (
	SoilClay SoilType = "clay"
	SoilLoam SoilType = "loam"
	SoilSand SoilType = "sand"
	SoilSilt SoilType = "silt"
)

type FieldStatus string

const (
	FieldActive FieldStatus = "active"
	FieldFallow FieldStatus = "fallow"
	FieldClosed FieldStatus = "closed"
)

type LocalWindow struct {
	StartMinute int `json:"start_minute"`
	EndMinute   int `json:"end_minute"`
}

func (w LocalWindow) Validate() error {
	if w.StartMinute < 0 || w.StartMinute >= 1440 || w.EndMinute <= 0 || w.EndMinute > 1440 {
		return NewError(CodeInvalid, "灌溉窗口必须位于一天之内")
	}
	if w.StartMinute >= w.EndMinute {
		return NewError(CodeInvalid, "灌溉窗口结束时间必须晚于开始时间")
	}
	return nil
}

func (w LocalWindow) Contains(t time.Time, location *time.Location) bool {
	local := t.In(location)
	minute := local.Hour()*60 + local.Minute()
	return minute >= w.StartMinute && minute < w.EndMinute
}

func (w LocalWindow) Label() string {
	return fmt.Sprintf("%02d:%02d-%02d:%02d", w.StartMinute/60, w.StartMinute%60, w.EndMinute/60, w.EndMinute%60)
}

type Field struct {
	Metadata
	FarmID   ID            `json:"farm_id"`
	Name     string        `json:"name"`
	Crop     string        `json:"crop"`
	Timezone string        `json:"timezone"`
	Soil     SoilType      `json:"soil"`
	AreaMu   float64       `json:"area_mu"`
	Status   FieldStatus   `json:"status"`
	Windows  []LocalWindow `json:"windows"`
}

func NewField(farmID ID, name, crop, timezone string, soil SoilType, area float64, windows []LocalWindow, now time.Time) (Field, error) {
	if farmID.Empty() {
		return Field{}, NewError(CodeInvalid, "农场标识不能为空")
	}
	name, err := CleanText(name, 2, 60, "地块名称")
	if err != nil {
		return Field{}, err
	}
	crop, err = CleanText(crop, 1, 40, "作物")
	if err != nil {
		return Field{}, err
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return Field{}, NewError(CodeInvalid, "地块时区无效")
	}
	if !validSoil(soil) {
		return Field{}, NewError(CodeInvalid, "土壤类型无效")
	}
	if area <= 0 || area > 100000 {
		return Field{}, NewError(CodeInvalid, "地块面积必须大于零且不超过十万亩")
	}
	if err := ValidateWindows(windows); err != nil {
		return Field{}, err
	}
	return Field{Metadata: NewMetadata("field", now), FarmID: farmID, Name: name, Crop: crop, Timezone: timezone, Soil: soil, AreaMu: area, Status: FieldActive, Windows: append([]LocalWindow(nil), windows...)}, nil
}

func validSoil(value SoilType) bool {
	switch value {
	case SoilClay, SoilLoam, SoilSand, SoilSilt:
		return true
	default:
		return false
	}
}

func ValidateWindows(windows []LocalWindow) error {
	if len(windows) == 0 || len(windows) > 6 {
		return NewError(CodeInvalid, "地块必须配置 1 到 6 个灌溉窗口")
	}
	for i, current := range windows {
		if err := current.Validate(); err != nil {
			return err
		}
		for j := 0; j < i; j++ {
			other := windows[j]
			if current.StartMinute < other.EndMinute && other.StartMinute < current.EndMinute {
				return NewError(CodeInvalid, "灌溉窗口不能重叠")
			}
		}
	}
	return nil
}

func (f *Field) SetStatus(status FieldStatus, now time.Time) error {
	if status != FieldActive && status != FieldFallow && status != FieldClosed {
		return NewError(CodeInvalid, "地块状态无效")
	}
	if f.Status == FieldClosed {
		return NewError(CodeInvalidState, "已关闭地块不能变更状态")
	}
	f.Status = status
	f.Touch(now)
	return nil
}
