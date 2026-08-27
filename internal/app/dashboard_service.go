package app

import (
	"context"
	"sort"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

func (a *App) Dashboard(ctx context.Context, farmID domain.ID) (domain.Dashboard, error) {
	result := domain.Dashboard{GeneratedAt: a.Clock.Now()}
	err := a.Repo.View(ctx, func(view store.View) error {
		state := view.State()
		result.Fields = len(store.FieldsByFarm(state, farmID))
		devices := store.DevicesByFarm(state, farmID)
		result.Devices = len(devices)
		for _, device := range devices {
			if device.Status == domain.DeviceOnline {
				result.OnlineDevices++
			}
		}
		for _, rollout := range store.RolloutsByFarm(state, farmID) {
			if !rollout.Terminal() && rollout.Status != domain.RolloutDraft && rollout.Status != domain.RolloutReady {
				result.ActiveRollouts++
			}
			if rollout.Status == domain.RolloutPausedWeather {
				result.WeatherBlocked++
			}
			summary := domain.RolloutSummary{ID: rollout.ID, Name: rollout.Name, Status: rollout.Status, CurrentWave: rollout.CurrentWave, TotalWaves: len(rollout.Waves), TotalTargets: len(rollout.Targets)}
			for _, wave := range rollout.Waves {
				summary.Succeeded += wave.Succeeded
				summary.Failed += wave.Failed
			}
			result.RecentRollouts = append(result.RecentRollouts, summary)
			if len(result.RecentRollouts) == 5 {
				break
			}
		}
		for _, drift := range store.DriftsByFarm(state, farmID) {
			if drift.Status == domain.DriftOpen || drift.Status == domain.DriftAcknowledged {
				result.OpenDrifts++
				result.Attention = append(result.Attention, domain.AttentionItem{Kind: "drift", Title: "设备配置漂移待处理", ResourceID: drift.ID, Severity: domain.SeverityWarning, OccurredAt: drift.LastObservedAt})
			}
		}
		for _, command := range state.Commands {
			if command.FarmID != farmID {
				continue
			}
			if command.Status == domain.CommandPending || command.Status == domain.CommandRetryWait {
				result.CommandsWaiting++
			}
			if command.Status == domain.CommandDead {
				result.CommandsFailed++
				result.Attention = append(result.Attention, domain.AttentionItem{Kind: "command", Title: "设备命令多次失败", ResourceID: command.ID, Severity: domain.SeverityCritical, OccurredAt: command.UpdatedAt})
			}
		}
		sort.Slice(result.Attention, func(i, j int) bool { return result.Attention[i].OccurredAt.After(result.Attention[j].OccurredAt) })
		if len(result.Attention) > 8 {
			result.Attention = result.Attention[:8]
		}
		return nil
	})
	return result, err
}
