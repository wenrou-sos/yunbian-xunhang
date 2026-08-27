package app

import (
	"context"
	"time"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

func (a *App) ListRollouts(ctx context.Context, farmID domain.ID) ([]domain.Rollout, error) {
	var result []domain.Rollout
	err := a.Repo.View(ctx, func(view store.View) error {
		if _, err := view.Farm(farmID); err != nil {
			return err
		}
		result = store.RolloutsByFarm(view.State(), farmID)
		return nil
	})
	return result, err
}
func (a *App) GetRollout(ctx context.Context, id domain.ID) (domain.Rollout, []domain.Command, error) {
	var rollout domain.Rollout
	var commands []domain.Command
	err := a.Repo.View(ctx, func(view store.View) error {
		value, err := view.Rollout(id)
		if err != nil {
			return err
		}
		rollout = value
		commands = store.CommandsForRollout(view.State(), id)
		return nil
	})
	return rollout, commands, err
}

func (a *App) StartRollout(ctx context.Context, id domain.ID, actor string, expected domain.Revision) (domain.Rollout, error) {
	now := a.Clock.Now()
	var result domain.Rollout
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		rollout, err := tx.Rollout(id)
		if err != nil {
			return err
		}
		if err := tx.CheckRevision(rollout.Revision, expected); err != nil {
			return err
		}
		before := string(rollout.Status)
		if err := rollout.Start(now); err != nil {
			return err
		}
		if err := createWaveCommands(tx, &rollout, rollout.CurrentWave, now); err != nil {
			return err
		}
		tx.State().Rollouts[id] = rollout
		event, err := domain.NewAudit(rollout.FarmID, actor, "rollout.started", "rollout", id, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(event.WithTransition(before, string(rollout.Status), "启动首批发布"))
		result = rollout
		return nil
	})
	return result, err
}

func createWaveCommands(tx store.Tx, rollout *domain.Rollout, waveNumber int, now time.Time) error {
	if waveNumber < 1 || waveNumber > len(rollout.Waves) {
		return domain.NewError(domain.CodeInvalid, "批次编号无效")
	}
	wave := &rollout.Waves[waveNumber-1]
	for _, deviceID := range wave.DeviceIDs {
		device, err := tx.Device(deviceID)
		if err != nil {
			return err
		}
		key := "rollout:" + rollout.ID.String() + ":wave:" + integer(waveNumber) + ":device:" + deviceID.String() + ":version:" + rollout.TemplateVersionID.String()
		if commandKeyExists(tx.State(), key) {
			continue
		}
		command, err := domain.NewCommand(rollout.FarmID, deviceID, domain.CommandApply, key, now)
		if err != nil {
			return err
		}
		command.RolloutID = rollout.ID
		command.TargetVersionID = rollout.TemplateVersionID
		command.PayloadDigest = rollout.TemplateVersionID.String()
		tx.State().Commands[command.ID] = command
		device.ExpectedVersionID = rollout.TemplateVersionID
		device.Touch(now)
		tx.State().Devices[device.ID] = device
	}
	wave.Status = domain.WaveRunning
	wave.Pending = len(wave.DeviceIDs)
	return nil
}

func (a *App) PauseRollout(ctx context.Context, id domain.ID, actor, reason string, weather bool, expected domain.Revision) (domain.Rollout, error) {
	now := a.Clock.Now()
	var result domain.Rollout
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		rollout, err := tx.Rollout(id)
		if err != nil {
			return err
		}
		if err := tx.CheckRevision(rollout.Revision, expected); err != nil {
			return err
		}
		before := string(rollout.Status)
		if err := rollout.Pause(reason, weather, now); err != nil {
			return err
		}
		tx.State().Rollouts[id] = rollout
		event, err := domain.NewAudit(rollout.FarmID, actor, "rollout.paused", "rollout", id, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(event.WithTransition(before, string(rollout.Status), reason))
		result = rollout
		return nil
	})
	return result, err
}

func (a *App) ResumeRollout(ctx context.Context, id domain.ID, actor string, expected domain.Revision) (domain.Rollout, error) {
	now := a.Clock.Now()
	var result domain.Rollout
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		rollout, err := tx.Rollout(id)
		if err != nil {
			return err
		}
		if err := tx.CheckRevision(rollout.Revision, expected); err != nil {
			return err
		}
		before := string(rollout.Status)
		if err := rollout.Resume(now); err != nil {
			return err
		}
		tx.State().Rollouts[id] = rollout
		event, err := domain.NewAudit(rollout.FarmID, actor, "rollout.resumed", "rollout", id, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(event.WithTransition(before, string(rollout.Status), "人工确认恢复"))
		result = rollout
		return nil
	})
	return result, err
}

func (a *App) AdvanceRollout(ctx context.Context, id domain.ID, actor string) (domain.Rollout, error) {
	now := a.Clock.Now()
	var result domain.Rollout
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		rollout, err := tx.Rollout(id)
		if err != nil {
			return err
		}
		if rollout.Status != domain.RolloutRunning {
			return domain.NewError(domain.CodeInvalidState, "只有运行中发布可以推进")
		}
		if rollout.CurrentWave < 1 || rollout.CurrentWave > len(rollout.Waves) {
			return domain.NewError(domain.CodeInvalidState, "当前批次无效")
		}
		wave := &rollout.Waves[rollout.CurrentWave-1]
		if err := wave.CanAdvance(now); err != nil {
			return err
		}
		wave.Status = domain.WaveSucceeded
		if rollout.CurrentWave == len(rollout.Waves) {
			rollout.Status = domain.RolloutCompleted
			at := now.UTC()
			rollout.CompletedAt = &at
		} else {
			rollout.CurrentWave++
			if err := createWaveCommands(tx, &rollout, rollout.CurrentWave, now); err != nil {
				return err
			}
		}
		rollout.Touch(now)
		tx.State().Rollouts[id] = rollout
		event, err := domain.NewAudit(rollout.FarmID, actor, "rollout.advanced", "rollout", id, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(event.WithDetail("wave", integer(rollout.CurrentWave)))
		result = rollout
		return nil
	})
	return result, err
}

func (a *App) RollbackRollout(ctx context.Context, id domain.ID, actor, reason string) (domain.Rollout, error) {
	now := a.Clock.Now()
	var result domain.Rollout
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		rollout, err := tx.Rollout(id)
		if err != nil {
			return err
		}
		if err := rollout.BeginRollback(reason, now); err != nil {
			return err
		}
		for _, target := range rollout.Targets {
			device, err := tx.Device(target.DeviceID)
			if err != nil {
				return err
			}
			if device.AppliedVersionID.Empty() || target.PreviousVersionID.Empty() || device.AppliedVersionID != rollout.TemplateVersionID {
				continue
			}
			key := "rollback:" + rollout.ID.String() + ":device:" + target.DeviceID.String() + ":version:" + target.PreviousVersionID.String()
			if commandKeyExists(tx.State(), key) {
				continue
			}
			command, err := domain.NewCommand(rollout.FarmID, target.DeviceID, domain.CommandRollback, key, now)
			if err != nil {
				return err
			}
			command.RolloutID = rollout.ID
			command.TargetVersionID = target.PreviousVersionID
			tx.State().Commands[command.ID] = command
		}
		tx.State().Rollouts[id] = rollout
		event, err := domain.NewAudit(rollout.FarmID, actor, "rollout.rollback_started", "rollout", id, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(event.WithTransition("active", string(rollout.Status), reason))
		result = rollout
		return nil
	})
	return result, err
}
