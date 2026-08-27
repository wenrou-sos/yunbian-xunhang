package domain

import "time"

type CommandKind string

const (
	CommandApply    CommandKind = "apply_config"
	CommandRollback CommandKind = "rollback_config"
	CommandRepair   CommandKind = "repair_drift"
	CommandIrrigate CommandKind = "irrigate"
)

type CommandStatus string

const (
	CommandPending      CommandStatus = "pending"
	CommandLeased       CommandStatus = "leased"
	CommandSent         CommandStatus = "sent"
	CommandAcknowledged CommandStatus = "acknowledged"
	CommandRetryWait    CommandStatus = "retry_wait"
	CommandDead         CommandStatus = "dead"
	CommandCancelled    CommandStatus = "cancelled"
)

type Command struct {
	Metadata
	FarmID          ID            `json:"farm_id"`
	DeviceID        ID            `json:"device_id"`
	RolloutID       ID            `json:"rollout_id,omitempty"`
	DriftID         ID            `json:"drift_id,omitempty"`
	ScheduleRunID   ID            `json:"schedule_run_id,omitempty"`
	TargetVersionID ID            `json:"target_version_id,omitempty"`
	Kind            CommandKind   `json:"kind"`
	Status          CommandStatus `json:"status"`
	IdempotencyKey  string        `json:"idempotency_key"`
	PayloadDigest   string        `json:"payload_digest"`
	Attempt         int           `json:"attempt"`
	MaxAttempts     int           `json:"max_attempts"`
	NextAttemptAt   time.Time     `json:"next_attempt_at"`
	LeaseOwner      string        `json:"lease_owner,omitempty"`
	LeaseUntil      *time.Time    `json:"lease_until,omitempty"`
	LastError       string        `json:"last_error,omitempty"`
	AcknowledgedAt  *time.Time    `json:"acknowledged_at,omitempty"`
}

func NewCommand(farmID, deviceID ID, kind CommandKind, key string, now time.Time) (Command, error) {
	if farmID.Empty() || deviceID.Empty() {
		return Command{}, NewError(CodeInvalid, "命令农场和设备不能为空")
	}
	if kind != CommandApply && kind != CommandRollback && kind != CommandRepair && kind != CommandIrrigate {
		return Command{}, NewError(CodeInvalid, "命令类型无效")
	}
	key, err := CleanText(key, 8, 180, "幂等键")
	if err != nil {
		return Command{}, err
	}
	return Command{Metadata: NewMetadata("cmd", now), FarmID: farmID, DeviceID: deviceID, Kind: kind, Status: CommandPending, IdempotencyKey: key, MaxAttempts: 5, NextAttemptAt: now.UTC()}, nil
}

func (c *Command) Lease(owner string, duration time.Duration, now time.Time) error {
	if c.Status != CommandPending && c.Status != CommandRetryWait && !(c.Status == CommandLeased && c.LeaseUntil != nil && !now.Before(*c.LeaseUntil)) {
		return NewError(CodeConflict, "命令当前不可领取")
	}
	if now.Before(c.NextAttemptAt) {
		return NewError(CodeConflict, "命令尚未到重试时间")
	}
	owner, err := CleanText(owner, 2, 80, "工作器")
	if err != nil {
		return err
	}
	if duration <= 0 || duration > 5*time.Minute {
		return NewError(CodeInvalid, "租约时长无效")
	}
	until := now.Add(duration).UTC()
	c.Status = CommandLeased
	c.LeaseOwner = owner
	c.LeaseUntil = &until
	c.Attempt++
	c.Touch(now)
	return nil
}

func (c *Command) MarkSent(owner string, now time.Time) error {
	if c.Status != CommandLeased || c.LeaseOwner != owner || c.LeaseUntil == nil || now.After(*c.LeaseUntil) {
		return NewError(CodeConflict, "命令租约无效")
	}
	c.Status = CommandSent
	c.Touch(now)
	return nil
}

func (c *Command) Fail(owner, message string, retryable bool, now time.Time) error {
	if c.Status != CommandLeased && c.Status != CommandSent {
		return NewError(CodeInvalidState, "命令当前不能失败")
	}
	if c.LeaseOwner != owner {
		return NewError(CodeConflict, "命令不属于当前工作器")
	}
	message, err := CleanText(message, 2, 300, "失败原因")
	if err != nil {
		return err
	}
	c.LastError = message
	c.LeaseOwner = ""
	c.LeaseUntil = nil
	if retryable && c.Attempt < c.MaxAttempts {
		c.Status = CommandRetryWait
		c.NextAttemptAt = now.Add(RetryDelay(c.Attempt)).UTC()
	} else {
		c.Status = CommandDead
	}
	c.Touch(now)
	return nil
}

func (c *Command) Acknowledge(now time.Time) error {
	if c.Status != CommandSent && c.Status != CommandLeased {
		return NewError(CodeInvalidState, "命令当前不能确认")
	}
	at := now.UTC()
	c.Status = CommandAcknowledged
	c.AcknowledgedAt = &at
	c.LeaseOwner = ""
	c.LeaseUntil = nil
	c.Touch(now)
	return nil
}

func RetryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 8 {
		attempt = 8
	}
	delay := time.Second * time.Duration(1<<(attempt-1))
	if delay > 2*time.Minute {
		return 2 * time.Minute
	}
	return delay
}
