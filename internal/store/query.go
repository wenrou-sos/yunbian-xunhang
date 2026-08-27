package store

import (
	"sort"
	"time"
	"yunbian-xunhang/internal/domain"
)

func Farms(state *State) []domain.Farm {
	values := make([]domain.Farm, 0, len(state.Farms))
	for _, value := range state.Farms {
		values = append(values, value)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].Name < values[j].Name })
	return values
}

func FieldsByFarm(state *State, farmID domain.ID) []domain.Field {
	var values []domain.Field
	for _, value := range state.Fields {
		if value.FarmID == farmID {
			values = append(values, value)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].Name < values[j].Name })
	return values
}

func DevicesByFarm(state *State, farmID domain.ID) []domain.Device {
	var values []domain.Device
	for _, value := range state.Devices {
		if value.FarmID == farmID {
			values = append(values, value)
		}
	}
	sort.Slice(values, func(i, j int) bool {
		if values[i].FieldID == values[j].FieldID {
			return values[i].Name < values[j].Name
		}
		return values[i].FieldID < values[j].FieldID
	})
	return values
}

func DevicesByField(state *State, fieldID domain.ID) []domain.Device {
	var values []domain.Device
	for _, value := range state.Devices {
		if value.FieldID == fieldID {
			values = append(values, value)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].Name < values[j].Name })
	return values
}

func TemplatesByFarm(state *State, farmID domain.ID) []domain.Template {
	var values []domain.Template
	for _, value := range state.Templates {
		if value.FarmID == farmID {
			values = append(values, value)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].UpdatedAt.After(values[j].UpdatedAt) })
	return values
}

func RolloutsByFarm(state *State, farmID domain.ID) []domain.Rollout {
	var values []domain.Rollout
	for _, value := range state.Rollouts {
		if value.FarmID == farmID {
			values = append(values, value)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].CreatedAt.After(values[j].CreatedAt) })
	return values
}

func ActiveRolloutForDevice(state *State, deviceID domain.ID, except domain.ID) *domain.Rollout {
	for _, rollout := range state.Rollouts {
		if rollout.ID == except || rollout.Terminal() || rollout.Status == domain.RolloutDraft || rollout.Status == domain.RolloutReady {
			continue
		}
		for _, target := range rollout.Targets {
			if target.DeviceID == deviceID {
				copy := rollout
				return &copy
			}
		}
	}
	return nil
}

func CommandsForRollout(state *State, rolloutID domain.ID) []domain.Command {
	var values []domain.Command
	for _, value := range state.Commands {
		if value.RolloutID == rolloutID {
			values = append(values, value)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].CreatedAt.Before(values[j].CreatedAt) })
	return values
}

func DueCommands(state *State, now time.Time, limit int) []domain.Command {
	var values []domain.Command
	for _, command := range state.Commands {
		available := command.Status == domain.CommandPending || command.Status == domain.CommandRetryWait || (command.Status == domain.CommandLeased && command.LeaseUntil != nil && !now.Before(*command.LeaseUntil))
		if available && !now.Before(command.NextAttemptAt) {
			values = append(values, command)
		}
	}
	sort.Slice(values, func(i, j int) bool {
		if values[i].NextAttemptAt.Equal(values[j].NextAttemptAt) {
			return values[i].CreatedAt.Before(values[j].CreatedAt)
		}
		return values[i].NextAttemptAt.Before(values[j].NextAttemptAt)
	})
	if limit > 0 && len(values) > limit {
		values = values[:limit]
	}
	return values
}

func ActiveWeatherForField(state *State, farmID, fieldID domain.ID, now time.Time) []domain.WeatherEvent {
	var values []domain.WeatherEvent
	for _, event := range state.WeatherEvents {
		if event.FarmID != farmID || !event.ActiveAt(now) {
			continue
		}
		if len(event.FieldIDs) != 0 {
			continue
		}
		values = append(values, event)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].StartsAt.Before(values[j].StartsAt) })
	return values
}

func DriftsByFarm(state *State, farmID domain.ID) []domain.Drift {
	var values []domain.Drift
	for _, value := range state.Drifts {
		if value.FarmID == farmID {
			values = append(values, value)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].LastObservedAt.After(values[j].LastObservedAt) })
	return values
}

func OpenDriftForDevice(state *State, deviceID domain.ID) *domain.Drift {
	for _, value := range state.Drifts {
		if value.DeviceID == deviceID && value.Status != domain.DriftResolved {
			copy := value
			return &copy
		}
	}
	return nil
}

func AuditByFarm(state *State, farmID domain.ID, limit int) []domain.AuditEvent {
	var values []domain.AuditEvent
	for index := len(state.Audits) - 1; index >= 0; index-- {
		value := state.Audits[index]
		if farmID.Empty() || value.FarmID == farmID {
			values = append(values, value)
			if limit > 0 && len(values) == limit {
				break
			}
		}
	}
	return values
}
