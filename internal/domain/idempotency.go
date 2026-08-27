package domain

import "time"

type IdempotencyRecord struct {
	Scope      string    `json:"scope"`
	Key        string    `json:"key"`
	ResourceID ID        `json:"resource_id"`
	StatusCode int       `json:"status_code"`
	Response   []byte    `json:"response,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

func NewIdempotencyRecord(scope, key string, resourceID ID, status int, response []byte, now time.Time) (IdempotencyRecord, error) {
	scope, err := CleanText(scope, 2, 80, "幂等范围")
	if err != nil {
		return IdempotencyRecord{}, err
	}
	key, err = CleanText(key, 8, 180, "幂等键")
	if err != nil {
		return IdempotencyRecord{}, err
	}
	if resourceID.Empty() || status < 200 || status > 599 {
		return IdempotencyRecord{}, NewError(CodeInvalid, "幂等结果无效")
	}
	return IdempotencyRecord{Scope: scope, Key: key, ResourceID: resourceID, StatusCode: status, Response: append([]byte(nil), response...), CreatedAt: now.UTC(), ExpiresAt: now.Add(7 * 24 * time.Hour).UTC()}, nil
}

func (r IdempotencyRecord) Active(now time.Time) bool { return now.Before(r.ExpiresAt) }
func IdempotencyMapKey(scope, key string) string      { return scope + "\x00" + key }
