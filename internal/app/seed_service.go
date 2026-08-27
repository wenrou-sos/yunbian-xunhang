package app

import (
	"context"
	"fmt"
	"time"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/store"
)

type DemoSeed struct {
	FarmID     domain.ID   `json:"farm_id"`
	FieldIDs   []domain.ID `json:"field_ids"`
	TemplateID domain.ID   `json:"template_id"`
	VersionID  domain.ID   `json:"version_id"`
	RolloutID  domain.ID   `json:"rollout_id"`
}

func (a *App) SeedDemo(ctx context.Context) (DemoSeed, error) {
	var existing domain.ID
	if err := a.Repo.View(ctx, func(view store.View) error {
		farms := store.Farms(view.State())
		if len(farms) > 0 {
			existing = farms[0].ID
		}
		return nil
	}); err != nil {
		return DemoSeed{}, err
	}
	if !existing.Empty() {
		return a.findDemo(ctx, existing)
	}
	farm, err := a.CreateFarm(ctx, "河套智慧农场", "内蒙古·巴彦淖尔", "Asia/Shanghai", "初始化程序")
	if err != nil {
		return DemoSeed{}, err
	}
	definitions := []struct {
		Name, Crop string
		Soil       domain.SoilType
		Area       float64
	}{{"东区一号田", "春小麦", domain.SoilLoam, 860}, {"南渠试验田", "玉米", domain.SoilClay, 420}, {"西坡节水田", "向日葵", domain.SoilSand, 610}}
	seed := DemoSeed{FarmID: farm.ID}
	for _, definition := range definitions {
		field, err := a.CreateField(ctx, farm.ID, definition.Name, definition.Crop, farm.Timezone, definition.Soil, definition.Area, []domain.LocalWindow{{StartMinute: 300, EndMinute: 480}, {StartMinute: 1080, EndMinute: 1260}}, "初始化程序")
		if err != nil {
			return DemoSeed{}, err
		}
		seed.FieldIDs = append(seed.FieldIDs, field.ID)
	}
	for fieldIndex, fieldID := range seed.FieldIDs {
		for deviceIndex := 1; deviceIndex <= 4; deviceIndex++ {
			capabilities := domain.Capabilities{ProtocolVersion: 3, ValveCount: 8, MinSampleSeconds: 30, Features: []string{"moisture", "rain_guard", "remote_valve"}}
			device, err := a.CreateDevice(ctx, farm.ID, fieldID, fmt.Sprintf("DT-%02d-%03d", fieldIndex+1, deviceIndex), fmt.Sprintf("%s控制器%02d", definitions[fieldIndex].Name, deviceIndex), domain.DeviceController, capabilities, "初始化程序")
			if err != nil {
				return DemoSeed{}, err
			}
			_, _, err = a.DeviceHeartbeat(ctx, device.ID, 1, a.Clock.Now().Add(-time.Duration(deviceIndex)*time.Minute))
			if err != nil {
				return DemoSeed{}, err
			}
		}
	}
	parameters := domain.IrrigationParameters{MoistureLowPercent: 28, MoistureHighPercent: 46, ValveSeconds: 900, SampleSeconds: 300, DailyLimitLitersMu: 1800, Windows: []domain.LocalWindow{{StartMinute: 300, EndMinute: 480}, {StartMinute: 1080, EndMinute: 1260}}, Requirement: domain.CapabilityRequirement{MinProtocolVersion: 2, RequiredValves: 4, MaxSampleSeconds: 60, Features: []string{"moisture", "rain_guard"}}, Weather: domain.WeatherProtection{PauseOnHeavyRain: true, PauseOnFrost: true, MaxForecastAgeMinutes: 120, RainThresholdMM: 12}}
	template, err := a.CreateTemplate(ctx, farm.ID, "春季保墒策略", "兼顾春小麦返青和玉米播前保墒的分时灌溉策略", "农艺师·李敏", parameters)
	if err != nil {
		return DemoSeed{}, err
	}
	version := template.Versions[0]
	version, err = a.SubmitTemplateVersion(ctx, template.ID, version.ID, "农艺师·李敏", version.Revision)
	if err != nil {
		return DemoSeed{}, err
	}
	version, err = a.ReviewTemplateVersion(ctx, template.ID, version.ID, true, "值班负责人·周宁", "参数符合春灌安全标准，可以进行灰度发布", version.Revision)
	if err != nil {
		return DemoSeed{}, err
	}
	plan, err := a.CreateRollout(ctx, CreateRolloutInput{FarmID: farm.ID, VersionID: version.ID, Name: "春灌首轮灰度", Actor: "发布管理员·陈晨", AutoAdvance: false, Selection: domain.TargetSelection{FieldIDs: seed.FieldIDs}, Policy: domain.WavePolicy{Percentages: []int{10, 30, 60}, MaxFailureRate: 0.15, ObservationSeconds: 60}})
	if err != nil {
		return DemoSeed{}, err
	}
	seed.TemplateID = template.ID
	seed.VersionID = version.ID
	seed.RolloutID = plan.Rollout.ID
	return seed, nil
}

func (a *App) findDemo(ctx context.Context, farmID domain.ID) (DemoSeed, error) {
	seed := DemoSeed{FarmID: farmID}
	err := a.Repo.View(ctx, func(view store.View) error {
		fields := store.FieldsByFarm(view.State(), farmID)
		for _, field := range fields {
			seed.FieldIDs = append(seed.FieldIDs, field.ID)
		}
		templates := store.TemplatesByFarm(view.State(), farmID)
		if len(templates) > 0 {
			seed.TemplateID = templates[0].ID
			if len(templates[0].Versions) > 0 {
				seed.VersionID = templates[0].Versions[len(templates[0].Versions)-1].ID
			}
		}
		rollouts := store.RolloutsByFarm(view.State(), farmID)
		if len(rollouts) > 0 {
			seed.RolloutID = rollouts[0].ID
		}
		return nil
	})
	return seed, err
}
