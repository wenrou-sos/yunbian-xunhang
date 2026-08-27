package domain

import (
	"fmt"
	"time"
)

type ScheduleStatus string

const (
	ScheduleActive ScheduleStatus = "active"
	SchedulePaused ScheduleStatus = "paused"
	ScheduleEnded  ScheduleStatus = "ended"
)

type IrrigationSchedule struct {
	Metadata
	FarmID            ID             `json:"farm_id"`
	FieldID           ID             `json:"field_id"`
	TemplateVersionID ID             `json:"template_version_id"`
	Name              string         `json:"name"`
	Timezone          string         `json:"timezone"`
	DaysOfWeek        []time.Weekday `json:"days_of_week"`
	StartMinute       int            `json:"start_minute"`
	Status            ScheduleStatus `json:"status"`
	StartDate         string         `json:"start_date"`
	EndDate           string         `json:"end_date,omitempty"`
}

type ScheduleRunStatus string

const (
	RunPending    ScheduleRunStatus = "pending"
	RunDispatched ScheduleRunStatus = "dispatched"
	RunSucceeded  ScheduleRunStatus = "succeeded"
	RunFailed     ScheduleRunStatus = "failed"
	RunSkipped    ScheduleRunStatus = "skipped"
)

type ScheduleRun struct {
	Metadata
	ScheduleID   ID                `json:"schedule_id"`
	FieldID      ID                `json:"field_id"`
	LocalDate    string            `json:"local_date"`
	ExecutionKey string            `json:"execution_key"`
	Status       ScheduleRunStatus `json:"status"`
	SkipReason   string            `json:"skip_reason,omitempty"`
	WaterLiters  float64           `json:"water_liters,omitempty"`
}

func NewSchedule(farmID, fieldID, versionID ID, name, timezone string, weekdays []time.Weekday, startMinute int, startDate, endDate string, now time.Time) (IrrigationSchedule, error) {
	if farmID.Empty() || fieldID.Empty() || versionID.Empty() {
		return IrrigationSchedule{}, NewError(CodeInvalid, "调度关联标识不能为空")
	}
	name, err := CleanText(name, 2, 80, "计划名称")
	if err != nil {
		return IrrigationSchedule{}, err
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return IrrigationSchedule{}, NewError(CodeInvalid, "调度时区无效")
	}
	if startMinute < 0 || startMinute >= 1440 {
		return IrrigationSchedule{}, NewError(CodeInvalid, "调度时间无效")
	}
	if len(weekdays) == 0 || len(weekdays) > 7 {
		return IrrigationSchedule{}, NewError(CodeInvalid, "调度星期不能为空")
	}
	seen := map[time.Weekday]bool{}
	for _, day := range weekdays {
		if day < time.Sunday || day > time.Saturday || seen[day] {
			return IrrigationSchedule{}, NewError(CodeInvalid, "调度星期包含重复或无效值")
		}
		seen[day] = true
	}
	if _, err := time.Parse("2006-01-02", startDate); err != nil {
		return IrrigationSchedule{}, NewError(CodeInvalid, "开始日期格式无效")
	}
	if endDate != "" {
		end, err := time.Parse("2006-01-02", endDate)
		if err != nil {
			return IrrigationSchedule{}, NewError(CodeInvalid, "结束日期格式无效")
		}
		start, _ := time.Parse("2006-01-02", startDate)
		if end.Before(start) {
			return IrrigationSchedule{}, NewError(CodeInvalid, "结束日期早于开始日期")
		}
	}
	return IrrigationSchedule{Metadata: NewMetadata("sched", now), FarmID: farmID, FieldID: fieldID, TemplateVersionID: versionID, Name: name, Timezone: timezone, DaysOfWeek: append([]time.Weekday(nil), weekdays...), StartMinute: startMinute, Status: ScheduleActive, StartDate: startDate, EndDate: endDate}, nil
}

func (s IrrigationSchedule) DueAt(now time.Time, tolerance time.Duration) bool {
	if s.Status != ScheduleActive {
		return false
	}
	location, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return false
	}
	local := now.In(location)
	date := local.Format("2006-01-02")
	if date < s.StartDate || (s.EndDate != "" && date > s.EndDate) {
		return false
	}
	match := false
	for _, day := range s.DaysOfWeek {
		if day == local.Weekday() {
			match = true
			break
		}
	}
	if !match {
		return false
	}
	minute := local.Hour()*60 + local.Minute()
	delta := time.Duration(minute-s.StartMinute)*time.Minute + time.Duration(local.Second())*time.Second
	return delta >= 0 && delta < tolerance
}

func (s IrrigationSchedule) ExecutionKey(now time.Time) string {
	location, _ := time.LoadLocation(s.Timezone)
	return fmt.Sprintf("schedule:%s:%s", s.ID, now.In(location).Format("2006-01-02"))
}

func NewScheduleRun(schedule IrrigationSchedule, now time.Time) ScheduleRun {
	location, _ := time.LoadLocation(schedule.Timezone)
	date := now.In(location).Format("2006-01-02")
	return ScheduleRun{Metadata: NewMetadata("run", now), ScheduleID: schedule.ID, FieldID: schedule.FieldID, LocalDate: date, ExecutionKey: schedule.ExecutionKey(now), Status: RunPending}
}

func (r *ScheduleRun) Skip(reason string, now time.Time) error {
	if r.Status != RunPending {
		return NewError(CodeInvalidState, "调度执行当前不能跳过")
	}
	reason, err := CleanText(reason, 4, 200, "跳过原因")
	if err != nil {
		return err
	}
	r.Status = RunSkipped
	r.SkipReason = reason
	r.Touch(now)
	return nil
}
