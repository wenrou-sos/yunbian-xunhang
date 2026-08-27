package app

import (
	"context"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

type CreateRolloutInput struct {
	FarmID      domain.ID
	VersionID   domain.ID
	Name, Actor string
	AutoAdvance bool
	Selection   domain.TargetSelection
	Policy      domain.WavePolicy
}
type RolloutPlanResult struct {
	Rollout  domain.Rollout          `json:"rollout"`
	Excluded []domain.ExcludedTarget `json:"excluded"`
}

func (a *App) CreateRollout(ctx context.Context, input CreateRolloutInput) (RolloutPlanResult, error) {
	now := a.Clock.Now()
	rollout, err := domain.NewRollout(input.FarmID, input.VersionID, input.Name, input.Actor, input.AutoAdvance, now)
	if err != nil {
		return RolloutPlanResult{}, err
	}
	result := RolloutPlanResult{}
	err = a.Repo.Update(ctx, func(tx store.Tx) error {
		version, err := tx.TemplateVersion(input.VersionID)
		if err != nil {
			return err
		}
		if version.Status != domain.TemplateApproved {
			return domain.NewError(domain.CodeInvalidState, "只有已批准模板版本可以发布")
		}
		template, err := tx.Template(version.TemplateID)
		if err != nil {
			return err
		}
		if template.FarmID != input.FarmID {
			return domain.NewError(domain.CodeInvalid, "模板版本不属于目标农场")
		}
		input.Selection.FarmID = input.FarmID
		selected := domain.SelectTargets(store.DevicesByFarm(tx.State(), input.FarmID), input.Selection, version.Parameters.Requirement)
		if len(selected.Included) == 0 {
			return domain.NewError(domain.CodeCapability, "没有符合要求的控制器")
		}
		for _, device := range selected.Included {
			if active := store.ActiveRolloutForDevice(tx.State(), device.ID, ""); active != nil {
				return domain.WithDetail(domain.NewError(domain.CodeConflict, "设备正参与其他发布"), "device_id", device.ID.String())
			}
		}
		waves, targets, err := domain.PlanWaves(selected.Included, input.Policy)
		if err != nil {
			return err
		}
		if err := rollout.Prepare(targets, waves, now); err != nil {
			return err
		}
		tx.State().Rollouts[rollout.ID] = rollout
		event, err := domain.NewAudit(input.FarmID, input.Actor, "rollout.prepared", "rollout", rollout.ID, now)
		if err != nil {
			return err
		}
		tx.AppendAudit(event.WithDetail("target_count", integer(len(targets))))
		result = RolloutPlanResult{Rollout: rollout, Excluded: selected.Excluded}
		return nil
	})
	return result, err
}

func integer(value int) string {
	if value == 0 {
		return "0"
	}
	digits := make([]byte, 0, 12)
	for value > 0 {
		digits = append(digits, byte('0'+value%10))
		value /= 10
	}
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}
	return string(digits)
}
