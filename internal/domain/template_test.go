package domain

import (
	"testing"
	"time"
)

func validParameters() IrrigationParameters {
	return IrrigationParameters{MoistureLowPercent: 25, MoistureHighPercent: 45, ValveSeconds: 600, SampleSeconds: 300, DailyLimitLitersMu: 1200, Windows: []LocalWindow{{StartMinute: 300, EndMinute: 420}}, Requirement: CapabilityRequirement{MinProtocolVersion: 2, RequiredValves: 2, MaxSampleSeconds: 60, Features: []string{"moisture"}}, Weather: WeatherProtection{PauseOnHeavyRain: true, MaxForecastAgeMinutes: 120, RainThresholdMM: 10}}
}
func TestTemplateApprovalSeparatesDuties(t *testing.T) {
	now := time.Date(2026, 4, 1, 8, 0, 0, 0, time.UTC)
	template, err := NewTemplate(NewID("farm"), "春灌策略", "春季返青阶段安全灌溉", now)
	if err != nil {
		t.Fatal(err)
	}
	version, err := template.AddVersion(validParameters(), "农艺师", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := version.Submit("农艺师", now); err != nil {
		t.Fatal(err)
	}
	if err := version.Review(true, "农艺师", "参数已经完成现场核对", now); err == nil {
		t.Fatal("提交人不应能审批自己的版本")
	}
	if err := version.Review(true, "值班负责人", "参数已经完成现场核对", now); err != nil {
		t.Fatal(err)
	}
	if version.Status != TemplateApproved {
		t.Fatalf("状态=%s", version.Status)
	}
}
func TestParametersRejectOverlappingWindows(t *testing.T) {
	value := validParameters()
	value.Windows = []LocalWindow{{StartMinute: 300, EndMinute: 400}, {StartMinute: 350, EndMinute: 500}}
	if err := value.Validate(); err == nil {
		t.Fatal("重叠窗口应被拒绝")
	}
}
