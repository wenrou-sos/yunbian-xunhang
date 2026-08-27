package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

type TemplateStatus string

const (
	TemplateDraft      TemplateStatus = "draft"
	TemplateReview     TemplateStatus = "review"
	TemplateApproved   TemplateStatus = "approved"
	TemplateRejected   TemplateStatus = "rejected"
	TemplateDeprecated TemplateStatus = "deprecated"
)

type WeatherProtection struct {
	PauseOnHeavyRain      bool    `json:"pause_on_heavy_rain"`
	PauseOnFrost          bool    `json:"pause_on_frost"`
	MaxForecastAgeMinutes int     `json:"max_forecast_age_minutes"`
	RainThresholdMM       float64 `json:"rain_threshold_mm"`
}

type IrrigationParameters struct {
	MoistureLowPercent  float64               `json:"moisture_low_percent"`
	MoistureHighPercent float64               `json:"moisture_high_percent"`
	ValveSeconds        int                   `json:"valve_seconds"`
	SampleSeconds       int                   `json:"sample_seconds"`
	DailyLimitLitersMu  float64               `json:"daily_limit_liters_mu"`
	Windows             []LocalWindow         `json:"windows"`
	Requirement         CapabilityRequirement `json:"requirement"`
	Weather             WeatherProtection     `json:"weather"`
}

func (p IrrigationParameters) Validate() error {
	if p.MoistureLowPercent < 0 || p.MoistureLowPercent >= 100 {
		return NewError(CodeInvalid, "湿度下限必须在 0 到 100 之间")
	}
	if p.MoistureHighPercent <= 0 || p.MoistureHighPercent > 100 {
		return NewError(CodeInvalid, "湿度上限必须在 0 到 100 之间")
	}
	if p.MoistureLowPercent >= p.MoistureHighPercent {
		return NewError(CodeInvalid, "湿度下限必须低于上限")
	}
	if p.ValveSeconds < 10 || p.ValveSeconds > 7200 {
		return NewError(CodeInvalid, "阀门持续时间必须在 10 到 7200 秒之间")
	}
	if p.SampleSeconds < 30 || p.SampleSeconds > 86400 {
		return NewError(CodeInvalid, "采样周期必须在 30 秒到 24 小时之间")
	}
	if p.DailyLimitLitersMu <= 0 || p.DailyLimitLitersMu > 50000 {
		return NewError(CodeInvalid, "每日亩均用水上限无效")
	}
	if err := ValidateWindows(p.Windows); err != nil {
		return err
	}
	if p.Weather.MaxForecastAgeMinutes < 5 || p.Weather.MaxForecastAgeMinutes > 1440 {
		return NewError(CodeInvalid, "天气数据有效期必须在 5 到 1440 分钟之间")
	}
	if p.Weather.RainThresholdMM < 0 || p.Weather.RainThresholdMM > 500 {
		return NewError(CodeInvalid, "降雨阈值无效")
	}
	return nil
}

type Template struct {
	Metadata
	FarmID      ID                `json:"farm_id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Versions    []TemplateVersion `json:"versions"`
}

type TemplateVersion struct {
	Metadata
	TemplateID   ID                   `json:"template_id"`
	Number       int                  `json:"number"`
	Status       TemplateStatus       `json:"status"`
	Parameters   IrrigationParameters `json:"parameters"`
	Digest       string               `json:"digest"`
	CreatedBy    string               `json:"created_by"`
	SubmittedBy  string               `json:"submitted_by,omitempty"`
	ReviewedBy   string               `json:"reviewed_by,omitempty"`
	ReviewReason string               `json:"review_reason,omitempty"`
	SubmittedAt  *time.Time           `json:"submitted_at,omitempty"`
	ReviewedAt   *time.Time           `json:"reviewed_at,omitempty"`
}

func NewTemplate(farmID ID, name, description string, now time.Time) (Template, error) {
	if farmID.Empty() {
		return Template{}, NewError(CodeInvalid, "农场标识不能为空")
	}
	name, err := CleanText(name, 2, 80, "模板名称")
	if err != nil {
		return Template{}, err
	}
	description, err = CleanText(description, 4, 300, "模板说明")
	if err != nil {
		return Template{}, err
	}
	return Template{Metadata: NewMetadata("tpl", now), FarmID: farmID, Name: name, Description: description}, nil
}

func (t *Template) AddVersion(parameters IrrigationParameters, actor string, now time.Time) (*TemplateVersion, error) {
	if err := parameters.Validate(); err != nil {
		return nil, err
	}
	actor, err := CleanText(actor, 2, 80, "创建人")
	if err != nil {
		return nil, err
	}
	for _, version := range t.Versions {
		if version.Status == TemplateDraft || version.Status == TemplateReview {
			return nil, NewError(CodeConflict, "模板已有未完成版本")
		}
	}
	version := TemplateVersion{Metadata: NewMetadata("ver", now), TemplateID: t.ID, Number: len(t.Versions) + 1, Status: TemplateDraft, Parameters: parameters, CreatedBy: actor}
	version.Digest = version.ComputeDigest()
	t.Versions = append(t.Versions, version)
	t.Touch(now)
	return &t.Versions[len(t.Versions)-1], nil
}

func (v TemplateVersion) ComputeDigest() string {
	payload, _ := json.Marshal(v.Parameters)
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func (v *TemplateVersion) Submit(actor string, now time.Time) error {
	if v.Status != TemplateDraft && v.Status != TemplateRejected {
		return NewError(CodeInvalidState, "只有草稿或被拒绝版本可以提交")
	}
	if err := v.Parameters.Validate(); err != nil {
		return err
	}
	actor, err := CleanText(actor, 2, 80, "提交人")
	if err != nil {
		return err
	}
	v.Status = TemplateReview
	v.SubmittedBy = actor
	at := now.UTC()
	v.SubmittedAt = &at
	v.Digest = v.ComputeDigest()
	v.Touch(now)
	return nil
}

func (v *TemplateVersion) Review(approve bool, actor, reason string, now time.Time) error {
	if v.Status != TemplateReview {
		return NewError(CodeInvalidState, "只有评审中的版本可以审批")
	}
	actor, err := CleanText(actor, 2, 80, "审批人")
	if err != nil {
		return err
	}
	if actor == v.SubmittedBy {
		return NewError(CodeForbidden, "提交人不能审批自己的版本")
	}
	reason, err = CleanText(reason, 4, 300, "审批原因")
	if err != nil {
		return err
	}
	if approve {
		v.Status = TemplateApproved
	} else {
		v.Status = TemplateRejected
	}
	v.ReviewedBy = actor
	v.ReviewReason = reason
	at := now.UTC()
	v.ReviewedAt = &at
	v.Touch(now)
	return nil
}

func (v *TemplateVersion) Deprecate(now time.Time) error {
	if v.Status != TemplateApproved {
		return NewError(CodeInvalidState, "只有已批准版本可以弃用")
	}
	v.Status = TemplateDeprecated
	v.Touch(now)
	return nil
}
