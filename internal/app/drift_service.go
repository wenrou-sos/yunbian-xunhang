package app

import (
	"context"
	"time"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

func (a *App) ListDrifts(ctx context.Context, farmID domain.ID) ([]domain.Drift, error) {
	var result []domain.Drift
	err := a.Repo.View(ctx, func(view store.View) error { result = store.DriftsByFarm(view.State(), farmID); return nil })
	return result, err
}

func (a *App) ScanDrifts(ctx context.Context) (int, int, error) {
	now := a.Clock.Now()
	created, updated := 0, 0
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		for id, device := range tx.State().Devices {
			if device.Status == domain.DeviceRetired || !device.HasDrift() {
				continue
			}
			digest := device.ExpectedVersionID.String()
			existing := store.OpenDriftForDevice(tx.State(), id)
			if existing != nil {
				value := *existing
				value.Observe(device.AppliedVersionID, device.AppliedDigest, now)
				tx.State().Drifts[value.ID] = value
				updated++
				continue
			}
			drift, err := domain.NewDrift(device, digest, now)
			if err != nil {
				return err
			}
			tx.State().Drifts[drift.ID] = drift
			created++
		}
		return nil
	})
	return created, updated, err
}

func (a *App) AcknowledgeDrift(ctx context.Context, id domain.ID, actor, reason string) (domain.Drift, error) {
	now := a.Clock.Now()
	var result domain.Drift
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		drift, err := tx.Drift(id)
		if err != nil {
			return err
		}
		if err := drift.Acknowledge(actor, reason, now); err != nil {
			return err
		}
		tx.State().Drifts[id] = drift
		audit, err := domain.NewAudit(drift.FarmID, actor, "drift.acknowledged", "drift", id, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(audit.WithDetail("device_id", drift.DeviceID.String()))
		result = drift
		return nil
	})
	return result, err
}

func (a *App) AcceptDrift(ctx context.Context, id domain.ID, actor, reason string, until time.Time) (domain.Drift, error) {
	now := a.Clock.Now()
	var result domain.Drift
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		drift, err := tx.Drift(id)
		if err != nil {
			return err
		}
		if err := drift.Accept(until, actor, reason, now); err != nil {
			return err
		}
		tx.State().Drifts[id] = drift
		audit, err := domain.NewAudit(drift.FarmID, actor, "drift.accepted", "drift", id, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(audit.WithDetail("until", until.UTC().Format(time.RFC3339)))
		result = drift
		return nil
	})
	return result, err
}

func (a *App) RepairDrift(ctx context.Context, id domain.ID, actor string) (domain.Drift, domain.Command, error) {
	now := a.Clock.Now()
	var result domain.Drift
	var command domain.Command
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		drift, err := tx.Drift(id)
		if err != nil {
			return err
		}
		device, err := tx.Device(drift.DeviceID)
		if err != nil {
			return err
		}
		if device.Status != domain.DeviceOnline {
			return domain.NewError(domain.CodeConflict, "设备离线，不能立即修复")
		}
		if active := store.ActiveRolloutForDevice(tx.State(), device.ID, ""); active != nil {
			return domain.NewError(domain.CodeConflict, "设备正参与发布")
		}
		if err := drift.BeginRepair(now); err != nil {
			return err
		}
		key := "drift:" + drift.ID.String() + ":version:" + drift.ExpectedVersionID.String()
		command, err = domain.NewCommand(drift.FarmID, drift.DeviceID, domain.CommandRepair, key, now)
		if err != nil {
			return err
		}
		command.DriftID = drift.ID
		command.TargetVersionID = drift.ExpectedVersionID
		tx.State().Commands[command.ID] = command
		tx.State().Drifts[id] = drift
		audit, err := domain.NewAudit(drift.FarmID, actor, "drift.repair_started", "drift", id, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(audit.WithCorrelation(command.ID.String()))
		result = drift
		return nil
	})
	return result, command, err
}
