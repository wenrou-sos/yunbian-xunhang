package domain

import "time"

type Farm struct {
	Metadata
	Name     string `json:"name"`
	Region   string `json:"region"`
	Timezone string `json:"timezone"`
	Active   bool   `json:"active"`
}

func NewFarm(name, region, timezone string, now time.Time) (Farm, error) {
	name, err := CleanText(name, 2, 60, "农场名称")
	if err != nil {
		return Farm{}, err
	}
	region, err = CleanText(region, 2, 80, "区域")
	if err != nil {
		return Farm{}, err
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return Farm{}, NewError(CodeInvalid, "农场时区无效")
	}
	return Farm{Metadata: NewMetadata("farm", now), Name: name, Region: region, Timezone: timezone, Active: true}, nil
}

func (f *Farm) Rename(name string, now time.Time) error {
	clean, err := CleanText(name, 2, 60, "农场名称")
	if err != nil {
		return err
	}
	f.Name = clean
	f.Touch(now)
	return nil
}

func (f *Farm) Deactivate(now time.Time) {
	f.Active = false
	f.Touch(now)
}
