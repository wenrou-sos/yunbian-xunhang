package domain

import "time"

type Dashboard struct {
	GeneratedAt     time.Time        `json:"generated_at"`
	Fields          int              `json:"fields"`
	Devices         int              `json:"devices"`
	OnlineDevices   int              `json:"online_devices"`
	ActiveRollouts  int              `json:"active_rollouts"`
	WeatherBlocked  int              `json:"weather_blocked"`
	OpenDrifts      int              `json:"open_drifts"`
	CommandsWaiting int              `json:"commands_waiting"`
	CommandsFailed  int              `json:"commands_failed"`
	RecentRollouts  []RolloutSummary `json:"recent_rollouts"`
	Attention       []AttentionItem  `json:"attention"`
}

type RolloutSummary struct {
	ID           ID            `json:"id"`
	Name         string        `json:"name"`
	Status       RolloutStatus `json:"status"`
	CurrentWave  int           `json:"current_wave"`
	TotalWaves   int           `json:"total_waves"`
	Succeeded    int           `json:"succeeded"`
	Failed       int           `json:"failed"`
	TotalTargets int           `json:"total_targets"`
}

type AttentionItem struct {
	Kind       string    `json:"kind"`
	Title      string    `json:"title"`
	ResourceID ID        `json:"resource_id"`
	Severity   Severity  `json:"severity"`
	OccurredAt time.Time `json:"occurred_at"`
}

func (d Dashboard) OnlineRate() float64 {
	if d.Devices == 0 {
		return 0
	}
	return float64(d.OnlineDevices) / float64(d.Devices)
}
