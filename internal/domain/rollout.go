package domain

import "time"

type RolloutStatus string

const (
	RolloutDraft         RolloutStatus = "draft"
	RolloutReady         RolloutStatus = "ready"
	RolloutRunning       RolloutStatus = "running"
	RolloutPaused        RolloutStatus = "paused"
	RolloutPausedWeather RolloutStatus = "paused_weather"
	RolloutRollingBack   RolloutStatus = "rolling_back"
	RolloutCompleted     RolloutStatus = "completed"
	RolloutRolledBack    RolloutStatus = "rolled_back"
	RolloutFailed        RolloutStatus = "failed"
	RolloutCancelled     RolloutStatus = "cancelled"
)

type RolloutTarget struct {
	DeviceID          ID  `json:"device_id"`
	FieldID           ID  `json:"field_id"`
	PreviousVersionID ID  `json:"previous_version_id,omitempty"`
	WaveNumber        int `json:"wave_number"`
}

type Rollout struct {
	Metadata
	FarmID            ID              `json:"farm_id"`
	Name              string          `json:"name"`
	TemplateVersionID ID              `json:"template_version_id"`
	Status            RolloutStatus   `json:"status"`
	Targets           []RolloutTarget `json:"targets"`
	Waves             []Wave          `json:"waves"`
	CurrentWave       int             `json:"current_wave"`
	AutoAdvance       bool            `json:"auto_advance"`
	CreatedBy         string          `json:"created_by"`
	PauseReason       string          `json:"pause_reason,omitempty"`
	RollbackReason    string          `json:"rollback_reason,omitempty"`
	StartedAt         *time.Time      `json:"started_at,omitempty"`
	CompletedAt       *time.Time      `json:"completed_at,omitempty"`
}

func NewRollout(farmID, versionID ID, name, actor string, autoAdvance bool, now time.Time) (Rollout, error) {
	if farmID.Empty() || versionID.Empty() {
		return Rollout{}, NewError(CodeInvalid, "农场和模板版本不能为空")
	}
	name, err := CleanText(name, 2, 80, "发布名称")
	if err != nil {
		return Rollout{}, err
	}
	actor, err = CleanText(actor, 2, 80, "创建人")
	if err != nil {
		return Rollout{}, err
	}
	return Rollout{Metadata: NewMetadata("roll", now), FarmID: farmID, Name: name, TemplateVersionID: versionID, Status: RolloutDraft, AutoAdvance: autoAdvance, CreatedBy: actor}, nil
}

func (r *Rollout) Prepare(targets []RolloutTarget, waves []Wave, now time.Time) error {
	if r.Status != RolloutDraft {
		return NewError(CodeInvalidState, "只有草稿发布可以准备")
	}
	if len(targets) == 0 || len(waves) == 0 {
		return NewError(CodeInvalid, "发布目标和批次不能为空")
	}
	seen := map[ID]bool{}
	for _, target := range targets {
		if seen[target.DeviceID] {
			return NewError(CodeInvalid, "发布目标包含重复设备")
		}
		if target.WaveNumber < 1 || target.WaveNumber > len(waves) {
			return NewError(CodeInvalid, "设备批次编号无效")
		}
		seen[target.DeviceID] = true
	}
	r.Targets = append([]RolloutTarget(nil), targets...)
	r.Waves = append([]Wave(nil), waves...)
	r.Status = RolloutReady
	r.Touch(now)
	return nil
}

func (r *Rollout) Start(now time.Time) error {
	if r.Status != RolloutReady {
		return NewError(CodeInvalidState, "只有已准备发布可以启动")
	}
	if len(r.Waves) == 0 {
		return NewError(CodeInvalid, "发布没有批次")
	}
	at := now.UTC()
	r.StartedAt = &at
	r.Status = RolloutRunning
	r.CurrentWave = 1
	r.Waves[0].Status = WaveRunning
	r.Waves[0].StartedAt = &at
	r.Touch(now)
	return nil
}

func (r *Rollout) Pause(reason string, weather bool, now time.Time) error {
	if r.Status != RolloutRunning {
		return NewError(CodeInvalidState, "只有运行中发布可以暂停")
	}
	reason, err := CleanText(reason, 4, 300, "暂停原因")
	if err != nil {
		return err
	}
	if weather {
		r.Status = RolloutPausedWeather
	} else {
		r.Status = RolloutPaused
	}
	r.PauseReason = reason
	r.Touch(now)
	return nil
}

func (r *Rollout) Resume(now time.Time) error {
	if r.Status != RolloutPaused && r.Status != RolloutPausedWeather {
		return NewError(CodeInvalidState, "当前发布不能恢复")
	}
	r.Status = RolloutRunning
	r.PauseReason = ""
	r.Touch(now)
	return nil
}

func (r *Rollout) BeginRollback(reason string, now time.Time) error {
	switch r.Status {
	case RolloutRunning, RolloutPaused, RolloutPausedWeather, RolloutFailed:
	default:
		return NewError(CodeInvalidState, "当前发布不能回滚")
	}
	reason, err := CleanText(reason, 4, 300, "回滚原因")
	if err != nil {
		return err
	}
	r.Status = RolloutRollingBack
	r.RollbackReason = reason
	r.Touch(now)
	return nil
}

func (r *Rollout) Cancel(reason string, now time.Time) error {
	if r.Status != RolloutDraft && r.Status != RolloutReady {
		return NewError(CodeInvalidState, "只有草稿或已准备发布可以取消")
	}
	if _, err := CleanText(reason, 4, 300, "取消原因"); err != nil {
		return err
	}
	r.Status = RolloutCancelled
	r.PauseReason = reason
	r.Touch(now)
	return nil
}

func (r Rollout) Terminal() bool {
	switch r.Status {
	case RolloutCompleted, RolloutRolledBack, RolloutCancelled:
		return true
	default:
		return false
	}
}
