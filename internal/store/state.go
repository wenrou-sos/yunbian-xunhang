package store

import (
	"time"
	"yunbian-xunhang/internal/domain"
)

const CurrentSchemaVersion = 1

type State struct {
	SchemaVersion int                                     `json:"schema_version"`
	Commit        uint64                                  `json:"commit"`
	SavedAt       time.Time                               `json:"saved_at"`
	Farms         map[domain.ID]domain.Farm               `json:"farms"`
	Fields        map[domain.ID]domain.Field              `json:"fields"`
	Devices       map[domain.ID]domain.Device             `json:"devices"`
	Templates     map[domain.ID]domain.Template           `json:"templates"`
	Rollouts      map[domain.ID]domain.Rollout            `json:"rollouts"`
	Commands      map[domain.ID]domain.Command            `json:"commands"`
	Reports       map[domain.ID]domain.DeviceReport       `json:"reports"`
	WeatherEvents map[domain.ID]domain.WeatherEvent       `json:"weather_events"`
	Drifts        map[domain.ID]domain.Drift              `json:"drifts"`
	Schedules     map[domain.ID]domain.IrrigationSchedule `json:"schedules"`
	ScheduleRuns  map[domain.ID]domain.ScheduleRun        `json:"schedule_runs"`
	Audits        []domain.AuditEvent                     `json:"audits"`
	Idempotency   map[string]domain.IdempotencyRecord     `json:"idempotency"`
	Observations  map[domain.ID]domain.SensorObservation  `json:"observations"`
	WaterUsage    map[domain.ID]domain.WaterUsage         `json:"water_usage"`
	Alerts        map[domain.ID]domain.Alert              `json:"alerts"`
}

func NewState() *State {
	return &State{
		SchemaVersion: CurrentSchemaVersion,
		Farms:         map[domain.ID]domain.Farm{}, Fields: map[domain.ID]domain.Field{}, Devices: map[domain.ID]domain.Device{},
		Templates: map[domain.ID]domain.Template{}, Rollouts: map[domain.ID]domain.Rollout{}, Commands: map[domain.ID]domain.Command{},
		Reports: map[domain.ID]domain.DeviceReport{}, WeatherEvents: map[domain.ID]domain.WeatherEvent{}, Drifts: map[domain.ID]domain.Drift{},
		Schedules: map[domain.ID]domain.IrrigationSchedule{}, ScheduleRuns: map[domain.ID]domain.ScheduleRun{}, Idempotency: map[string]domain.IdempotencyRecord{},
		Observations: map[domain.ID]domain.SensorObservation{}, WaterUsage: map[domain.ID]domain.WaterUsage{}, Alerts: map[domain.ID]domain.Alert{},
	}
}

func (s *State) Normalize() {
	if s.Farms == nil {
		s.Farms = map[domain.ID]domain.Farm{}
	}
	if s.Fields == nil {
		s.Fields = map[domain.ID]domain.Field{}
	}
	if s.Devices == nil {
		s.Devices = map[domain.ID]domain.Device{}
	}
	if s.Templates == nil {
		s.Templates = map[domain.ID]domain.Template{}
	}
	if s.Rollouts == nil {
		s.Rollouts = map[domain.ID]domain.Rollout{}
	}
	if s.Commands == nil {
		s.Commands = map[domain.ID]domain.Command{}
	}
	if s.Reports == nil {
		s.Reports = map[domain.ID]domain.DeviceReport{}
	}
	if s.WeatherEvents == nil {
		s.WeatherEvents = map[domain.ID]domain.WeatherEvent{}
	}
	if s.Drifts == nil {
		s.Drifts = map[domain.ID]domain.Drift{}
	}
	if s.Schedules == nil {
		s.Schedules = map[domain.ID]domain.IrrigationSchedule{}
	}
	if s.ScheduleRuns == nil {
		s.ScheduleRuns = map[domain.ID]domain.ScheduleRun{}
	}
	if s.Idempotency == nil {
		s.Idempotency = map[string]domain.IdempotencyRecord{}
	}
	if s.Observations == nil {
		s.Observations = map[domain.ID]domain.SensorObservation{}
	}
	if s.WaterUsage == nil {
		s.WaterUsage = map[domain.ID]domain.WaterUsage{}
	}
	if s.Alerts == nil {
		s.Alerts = map[domain.ID]domain.Alert{}
	}
}

func (s *State) Empty() bool {
	return len(s.Farms) == 0 && len(s.Fields) == 0 && len(s.Devices) == 0 && len(s.Templates) == 0
}

func (s *State) PrepareCommit(at time.Time) {
	s.Commit++
	s.SavedAt = at.UTC()
}
