package app

import (
	"context"
	"time"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

func (a *App) ListDevices(ctx context.Context, farmID domain.ID) ([]domain.Device, error) {
	var result []domain.Device
	err := a.Repo.View(ctx, func(view store.View) error {
		if _, err := view.Farm(farmID); err != nil {
			return err
		}
		result = store.DevicesByFarm(view.State(), farmID)
		return nil
	})
	return result, err
}
func (a *App) CreateDevice(ctx context.Context, farmID, fieldID domain.ID, serial, name string, kind domain.DeviceKind, capabilities domain.Capabilities, actor string) (domain.Device, error) {
	now := a.Clock.Now()
	device, err := domain.NewDevice(farmID, fieldID, serial, name, kind, capabilities, now)
	if err != nil {
		return domain.Device{}, err
	}
	err = a.Repo.Update(ctx, func(tx store.Tx) error {
		field, err := tx.Field(fieldID)
		if err != nil {
			return err
		}
		if field.FarmID != farmID {
			return domain.NewError(domain.CodeInvalid, "设备与地块不属于同一农场")
		}
		for _, existing := range tx.State().Devices {
			if existing.Serial == serial {
				return domain.NewError(domain.CodeConflict, "设备序列号已经存在")
			}
		}
		tx.State().Devices[device.ID] = device
		event, err := domain.NewAudit(farmID, actor, "device.registered", "device", device.ID, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(event.WithDetail("serial", serial))
		return nil
	})
	return device, err
}
func (a *App) DeviceHeartbeat(ctx context.Context, deviceID domain.ID, sequence uint64, reportedAt time.Time) (domain.Device, bool, error) {
	now := a.Clock.Now()
	var result domain.Device
	compensation := false
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		device, err := tx.Device(deviceID)
		if err != nil {
			return err
		}
		wasOffline := device.Status == domain.DeviceOffline
		if err := device.Heartbeat(sequence, reportedAt); err != nil {
			return err
		}
		tx.State().Devices[device.ID] = device
		result = device
		if wasOffline && device.HasDrift() && store.ActiveRolloutForDevice(tx.State(), device.ID, "") == nil {
			key := "compensate:" + device.ID.String() + ":" + device.ExpectedVersionID.String()
			command, err := domain.NewCommand(device.FarmID, device.ID, domain.CommandRepair, key, now)
			if err != nil {
				return err
			}
			command.TargetVersionID = device.ExpectedVersionID
			if !commandKeyExists(tx.State(), key) {
				tx.State().Commands[command.ID] = command
				compensation = true
			}
		}
		return nil
	})
	return result, compensation, err
}
func (a *App) MarkOfflineDevices(ctx context.Context, threshold time.Duration) (int, error) {
	now := a.Clock.Now()
	count := 0
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		for id, device := range tx.State().Devices {
			if device.Status != domain.DeviceOnline || device.LastHeartbeatAt == nil || now.Sub(*device.LastHeartbeatAt) < threshold {
				continue
			}
			device.MarkOffline(now)
			tx.State().Devices[id] = device
			count++
		}
		return nil
	})
	return count, err
}

func commandKeyExists(state *store.State, key string) bool {
	for _, command := range state.Commands {
		if command.IdempotencyKey == key {
			return true
		}
	}
	return false
}
