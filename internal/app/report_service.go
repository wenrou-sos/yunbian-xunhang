package app

import (
	"context"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

func (a *App) ReceiveReport(ctx context.Context, report domain.DeviceReport) (bool, error) {
	now := a.Clock.Now()
	duplicate := false
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		for _, existing := range tx.State().Reports {
			if existing.IdempotencyKey == report.IdempotencyKey {
				duplicate = true
				return nil
			}
		}
		device, err := tx.Device(report.DeviceID)
		if err != nil {
			return err
		}
		if report.Sequence <= device.LastReportSequence {
			return domain.NewError(domain.CodeConflict, "设备回报序号已经处理")
		}
		device.LastReportSequence = report.Sequence
		device.Status = domain.DeviceOnline
		device.LastHeartbeatAt = &now
		mergeReportedConfiguration(&device, report)
		device.Touch(now)
		tx.State().Devices[device.ID] = device
		tx.State().Reports[report.ID] = report
		if !report.CommandID.Empty() {
			command, err := tx.Command(report.CommandID)
			if err != nil {
				return err
			}
			if report.Result == domain.ReportApplied {
				if command.Status == domain.CommandLeased {
					_ = command.MarkSent(command.LeaseOwner, now)
				}
				if err := command.Acknowledge(now); err != nil {
					return err
				}
				if !command.RolloutID.Empty() {
					rollout, err := tx.Rollout(command.RolloutID)
					if err == nil {
						updateWaveStats(&rollout, device.ID, true, now)
						tx.State().Rollouts[rollout.ID] = rollout
					}
				}
			} else {
				if command.Status == domain.CommandLeased || command.Status == domain.CommandSent {
					owner := command.LeaseOwner
					if owner == "" {
						owner = "device"
					}
					_ = command.Fail(owner, report.Reason, report.Result == domain.ReportFailed, now)
				}
				if !command.RolloutID.Empty() {
					rollout, err := tx.Rollout(command.RolloutID)
					if err == nil {
						updateWaveStats(&rollout, device.ID, false, now)
						tx.State().Rollouts[rollout.ID] = rollout
					}
				}
			}
			tx.State().Commands[command.ID] = command
		}
		event, err := domain.NewAudit(device.FarmID, device.Name, "device.report_received", "device", device.ID, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(event.WithDetail("result", string(report.Result)))
		return nil
	})
	return duplicate, err
}

func mergeReportedConfiguration(device *domain.Device, report domain.DeviceReport) {
	// 只有确认应用成功的回报才能更新设备配置快照；失败或被拒绝的回报
	// 其载荷中的版本仅代表设备尝试或拒绝的目标，不能写回已应用版本，
	// 否则漂移扫描与自动修复会基于错误的版本判断设备状态。
	if report.Result != domain.ReportApplied {
		return
	}
	if report.AppliedVersionID.Empty() {
		return
	}
	device.AppliedVersionID = report.AppliedVersionID
	device.AppliedDigest = report.AppliedDigest
	if report.CommandID.Empty() {
		device.ExpectedVersionID = report.AppliedVersionID
	}
}
