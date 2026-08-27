package domain

import "time"

type AuditEvent struct {
	ID            ID                `json:"id"`
	FarmID        ID                `json:"farm_id"`
	Actor         string            `json:"actor"`
	Action        string            `json:"action"`
	ResourceType  string            `json:"resource_type"`
	ResourceID    ID                `json:"resource_id"`
	BeforeState   string            `json:"before_state,omitempty"`
	AfterState    string            `json:"after_state,omitempty"`
	Reason        string            `json:"reason,omitempty"`
	CorrelationID string            `json:"correlation_id,omitempty"`
	Details       map[string]string `json:"details,omitempty"`
	OccurredAt    time.Time         `json:"occurred_at"`
}

func NewAudit(farmID ID, actor, action, resourceType string, resourceID ID, now time.Time) (AuditEvent, error) {
	if farmID.Empty() || resourceID.Empty() {
		return AuditEvent{}, NewError(CodeInvalid, "审计关联标识不能为空")
	}
	actor, err := CleanText(actor, 2, 80, "操作人")
	if err != nil {
		return AuditEvent{}, err
	}
	action, err = CleanText(action, 2, 80, "审计动作")
	if err != nil {
		return AuditEvent{}, err
	}
	resourceType, err = CleanText(resourceType, 2, 60, "资源类型")
	if err != nil {
		return AuditEvent{}, err
	}
	return AuditEvent{ID: NewID("audit"), FarmID: farmID, Actor: actor, Action: action, ResourceType: resourceType, ResourceID: resourceID, Details: map[string]string{}, OccurredAt: now.UTC()}, nil
}

func (e AuditEvent) WithTransition(before, after, reason string) AuditEvent {
	e.BeforeState = before
	e.AfterState = after
	e.Reason = reason
	return e
}
func (e AuditEvent) WithCorrelation(value string) AuditEvent { e.CorrelationID = value; return e }
func (e AuditEvent) WithDetail(key, value string) AuditEvent {
	if e.Details == nil {
		e.Details = map[string]string{}
	}
	e.Details[key] = value
	return e
}
