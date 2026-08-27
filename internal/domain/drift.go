package domain

import "time"

type DriftStatus string

const (
	DriftOpen         DriftStatus = "open"
	DriftAcknowledged DriftStatus = "acknowledged"
	DriftRepairing    DriftStatus = "repairing"
	DriftResolved     DriftStatus = "resolved"
	DriftAccepted     DriftStatus = "accepted"
)

type Drift struct {
	Metadata
	FarmID            ID          `json:"farm_id"`
	DeviceID          ID          `json:"device_id"`
	ExpectedVersionID ID          `json:"expected_version_id"`
	ObservedVersionID ID          `json:"observed_version_id,omitempty"`
	ExpectedDigest    string      `json:"expected_digest"`
	ObservedDigest    string      `json:"observed_digest"`
	Status            DriftStatus `json:"status"`
	FirstObservedAt   time.Time   `json:"first_observed_at"`
	LastObservedAt    time.Time   `json:"last_observed_at"`
	AcknowledgedBy    string      `json:"acknowledged_by,omitempty"`
	Reason            string      `json:"reason,omitempty"`
	AcceptedUntil     *time.Time  `json:"accepted_until,omitempty"`
	ResolvedAt        *time.Time  `json:"resolved_at,omitempty"`
}

func NewDrift(device Device, expectedDigest string, now time.Time) (Drift, error) {
	if device.ExpectedVersionID.Empty() {
		return Drift{}, NewError(CodeInvalid, "设备没有期望版本")
	}
	if !device.HasDrift() {
		return Drift{}, NewError(CodeConflict, "设备当前没有漂移")
	}
	return Drift{Metadata: NewMetadata("drift", now), FarmID: device.FarmID, DeviceID: device.ID, ExpectedVersionID: device.ExpectedVersionID, ObservedVersionID: device.AppliedVersionID, ExpectedDigest: expectedDigest, ObservedDigest: device.AppliedDigest, Status: DriftOpen, FirstObservedAt: now.UTC(), LastObservedAt: now.UTC()}, nil
}

func (d *Drift) Observe(version ID, digest string, now time.Time) {
	d.ObservedVersionID = version
	d.ObservedDigest = digest
	d.LastObservedAt = now.UTC()
	if d.Status == DriftAccepted && d.AcceptedUntil != nil && !now.Before(*d.AcceptedUntil) {
		d.Status = DriftOpen
		d.AcceptedUntil = nil
	}
	d.Touch(now)
}

func (d *Drift) Acknowledge(actor, reason string, now time.Time) error {
	if d.Status != DriftOpen {
		return NewError(CodeInvalidState, "只有待处理漂移可以确认")
	}
	actor, err := CleanText(actor, 2, 80, "处理人")
	if err != nil {
		return err
	}
	reason, err = CleanText(reason, 4, 300, "确认原因")
	if err != nil {
		return err
	}
	d.Status = DriftAcknowledged
	d.AcknowledgedBy = actor
	d.Reason = reason
	d.Touch(now)
	return nil
}

func (d *Drift) Accept(until time.Time, actor, reason string, now time.Time) error {
	if d.Status != DriftOpen && d.Status != DriftAcknowledged {
		return NewError(CodeInvalidState, "当前漂移不能接受")
	}
	if !until.After(now) || until.After(now.Add(90*24*time.Hour)) {
		return NewError(CodeInvalid, "接受到期时间必须在未来 90 天内")
	}
	actor, err := CleanText(actor, 2, 80, "处理人")
	if err != nil {
		return err
	}
	reason, err = CleanText(reason, 4, 300, "接受原因")
	if err != nil {
		return err
	}
	at := until.UTC()
	d.Status = DriftAccepted
	d.AcceptedUntil = &at
	d.AcknowledgedBy = actor
	d.Reason = reason
	d.Touch(now)
	return nil
}

func (d *Drift) BeginRepair(now time.Time) error {
	if d.Status != DriftAcknowledged && d.Status != DriftOpen {
		return NewError(CodeInvalidState, "当前漂移不能修复")
	}
	d.Status = DriftRepairing
	d.Touch(now)
	return nil
}

func (d *Drift) Resolve(now time.Time) error {
	if d.Status != DriftRepairing {
		return NewError(CodeInvalidState, "只有修复中的漂移可以解决")
	}
	at := now.UTC()
	d.Status = DriftResolved
	d.ResolvedAt = &at
	d.Touch(now)
	return nil
}
