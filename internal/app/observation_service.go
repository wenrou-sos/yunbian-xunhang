package app

import (
	"context"
	"sort"
	"time"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

type ObservationResult struct {
	Observation domain.SensorObservation `json:"observation"`
	Alerts      []domain.Alert           `json:"alerts"`
}

func (a *App) IngestObservation(ctx context.Context, observation domain.SensorObservation) (ObservationResult, error) {
	now := a.Clock.Now()
	result := ObservationResult{Observation: observation}
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		device, err := tx.Device(observation.DeviceID)
		if err != nil {
			return err
		}
		field, err := tx.Field(observation.FieldID)
		if err != nil {
			return err
		}
		if device.FieldID != field.ID || device.FarmID != observation.FarmID || field.FarmID != observation.FarmID {
			return domain.NewError(domain.CodeInvalid, "观测设备、地块和农场关联不一致")
		}
		for _, existing := range tx.State().Observations {
			if existing.DeviceID == observation.DeviceID && existing.Sequence == observation.Sequence {
				result.Observation = existing
				return nil
			}
		}
		var parameters *domain.IrrigationParameters
		if !device.ExpectedVersionID.Empty() {
			version, versionErr := tx.TemplateVersion(device.ExpectedVersionID)
			if versionErr == nil {
				copy := version.Parameters
				parameters = &copy
			}
		}
		result.Alerts = domain.AlertsFromObservation(observation, parameters, now)
		tx.State().Observations[observation.ID] = observation
		for _, alert := range result.Alerts {
			tx.State().Alerts[alert.ID] = alert
		}
		if observation.FlowLiters > 0 {
			location, err := time.LoadLocation(field.Timezone)
			if err != nil {
				return err
			}
			localDate := observation.ObservedAt.In(location).Format("2006-01-02")
			for id, existing := range tx.State().WaterUsage {
				if !existing.MatchesDeviceDay(observation.DeviceID, localDate) {
					continue
				}
				existing.Liters = observation.FlowLiters
				existing.RecordedAt = now
				existing.Touch(now)
				tx.State().WaterUsage[id] = existing
				return nil
			}
			usage, err := domain.NewWaterUsage(observation.FarmID, observation.FieldID, observation.DeviceID, localDate, observation.FlowLiters, field.AreaMu, now)
			if err != nil {
				return err
			}
			tx.State().WaterUsage[usage.ID] = usage
		}
		audit, err := domain.NewAudit(observation.FarmID, device.Name, "observation.ingested", "observation", observation.ID, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(audit.WithDetail("quality", string(observation.Quality)))
		return nil
	})
	return result, err
}

func (a *App) ListObservations(ctx context.Context, farmID domain.ID, limit int) ([]domain.SensorObservation, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	var result []domain.SensorObservation
	err := a.Repo.View(ctx, func(view store.View) error {
		for _, observation := range view.State().Observations {
			if observation.FarmID == farmID {
				result = append(result, observation)
			}
		}
		sort.Slice(result, func(i, j int) bool { return result[i].ObservedAt.After(result[j].ObservedAt) })
		if len(result) > limit {
			result = result[:limit]
		}
		return nil
	})
	return result, err
}

func (a *App) ListAlerts(ctx context.Context, farmID domain.ID, limit int) ([]domain.Alert, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var result []domain.Alert
	err := a.Repo.View(ctx, func(view store.View) error {
		for _, alert := range view.State().Alerts {
			if alert.FarmID == farmID {
				result = append(result, alert)
			}
		}
		sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
		if len(result) > limit {
			result = result[:limit]
		}
		return nil
	})
	return result, err
}

func (a *App) EvaluateFieldBudget(ctx context.Context, fieldID, versionID domain.ID, localDate string, requestedLiters float64) (domain.BudgetDecision, error) {
	var result domain.BudgetDecision
	err := a.Repo.View(ctx, func(view store.View) error {
		field, err := view.Field(fieldID)
		if err != nil {
			return err
		}
		version, err := view.TemplateVersion(versionID)
		if err != nil {
			return err
		}
		var records []domain.WaterUsage
		for _, usage := range view.State().WaterUsage {
			records = append(records, usage)
		}
		consumed := domain.SumWaterUsage(records, fieldID, localDate)
		result = domain.EvaluateWaterBudget(field.AreaMu, version.Parameters.DailyLimitLitersMu, consumed, requestedLiters)
		return nil
	})
	return result, err
}
