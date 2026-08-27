package domain

import (
	"strings"
	"time"
)

type Revision int64

type Metadata struct {
	ID        ID        `json:"id"`
	Revision  Revision  `json:"revision"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewMetadata(prefix string, now time.Time) Metadata {
	now = now.UTC()
	return Metadata{ID: NewID(prefix), Revision: 1, CreatedAt: now, UpdatedAt: now}
}

func (m *Metadata) Touch(now time.Time) {
	m.Revision++
	m.UpdatedAt = now.UTC()
}

func CleanText(value string, min, max int, label string) (string, error) {
	value = strings.Join(strings.Fields(value), " ")
	count := len([]rune(value))
	if count < min || count > max {
		return "", Errorf(CodeInvalid, "%s长度必须在 %d 到 %d 个字符之间", label, min, max)
	}
	return value, nil
}

func CopyStrings(values []string) []string {
	result := make([]string, len(values))
	copy(result, values)
	return result
}
