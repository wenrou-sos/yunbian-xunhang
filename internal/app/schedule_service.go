package app

import (
	"context"
	"time"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

func (a *App) ListSchedules(ctx context.Context, farmID domain.ID) ([]domain.IrrigationSchedule, error) {
	var result []domain.IrrigationSchedule
	err := a.Repo.View(ctx, func(view store.View) error {
		for _, schedule := range view.State().Schedules {
			if schedule.FarmID == farmID {
				result = append(result, schedule)
			}
		}
		return nil
	})
	return result, err
}
func (a *App) CreateSchedule(ctx context.Context, schedule domain.IrrigationSchedule, actor string) (domain.IrrigationSchedule, error) {
	now := a.Clock.Now()
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		field, err := tx.Field(schedule.FieldID)
		if err != nil {
			return err
		}
		version, err := tx.TemplateVersion(schedule.TemplateVersionID)
		if err != nil {
			return err
		}
		if field.FarmID != schedule.FarmID || version.Status != domain.TemplateApproved {
			return domain.NewError(domain.CodeInvalid, "调度关联不一致或模板未批准")
		}
		tx.State().Schedules[schedule.ID] = schedule
		audit, err := domain.NewAudit(schedule.FarmID, actor, "schedule.created", "schedule", schedule.ID, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(audit)
		return nil
	})
	return schedule, err
}

func (a *App) RunDueSchedules(ctx context.Context, tolerance time.Duration) (int, int, error) {
	now := a.Clock.Now()
	dispatched, skipped := 0, 0
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		for _, schedule := range tx.State().Schedules {
			if !schedule.DueAt(now, tolerance) {
				continue
			}
			key := schedule.ExecutionKey(now)
			exists := false
			for _, run := range tx.State().ScheduleRuns {
				if run.ExecutionKey == key {
					exists = true
					break
				}
			}
			if exists {
				continue
			}
			run := domain.NewScheduleRun(schedule, now)
			field, err := tx.Field(schedule.FieldID)
			if err != nil {
				return err
			}
			deviceList := store.DevicesByField(tx.State(), schedule.FieldID)
			var controller *domain.Device
			for _, value := range deviceList {
				if value.Kind == domain.DeviceController && value.Status == domain.DeviceOnline {
					copy := value
					controller = &copy
					break
				}
			}
			reason := ""
			if field.Status != domain.FieldActive {
				reason = "地块当前不可灌溉"
			} else if controller == nil {
				reason = "没有在线控制器"
			} else {
				version, err := tx.TemplateVersion(schedule.TemplateVersionID)
				if err != nil {
					return err
				}
				for _, weather := range store.ActiveWeatherForField(tx.State(), schedule.FarmID, schedule.FieldID, now) {
					if domain.WeatherBlocks(version.Parameters, weather, now) {
						reason = "天气保护阻止执行"
						break
					}
				}
			}
			if reason != "" {
				_ = run.Skip(reason, now)
				skipped++
			} else {
				command, err := domain.NewCommand(schedule.FarmID, controller.ID, domain.CommandIrrigate, key, now)
				if err != nil {
					return err
				}
				command.ScheduleRunID = run.ID
				command.TargetVersionID = schedule.TemplateVersionID
				tx.State().Commands[command.ID] = command
				run.Status = domain.RunDispatched
				run.Touch(now)
				dispatched++
			}
			tx.State().ScheduleRuns[run.ID] = run
		}
		return nil
	})
	return dispatched, skipped, err
}
