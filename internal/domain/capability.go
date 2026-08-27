package domain

import "sort"

type Capabilities struct {
	ProtocolVersion  int      `json:"protocol_version"`
	ValveCount       int      `json:"valve_count"`
	MinSampleSeconds int      `json:"min_sample_seconds"`
	Features         []string `json:"features"`
}

func (c Capabilities) Validate() error {
	if c.ProtocolVersion < 1 || c.ProtocolVersion > 10 {
		return NewError(CodeInvalid, "协议版本超出支持范围")
	}
	if c.ValveCount < 0 || c.ValveCount > 128 {
		return NewError(CodeInvalid, "阀门数量超出支持范围")
	}
	if c.MinSampleSeconds < 5 || c.MinSampleSeconds > 86400 {
		return NewError(CodeInvalid, "最小采样周期无效")
	}
	seen := map[string]bool{}
	for _, feature := range c.Features {
		if feature == "" || seen[feature] {
			return NewError(CodeInvalid, "设备能力包含空值或重复值")
		}
		seen[feature] = true
	}
	return nil
}

func (c Capabilities) Supports(requirement CapabilityRequirement) (bool, []string) {
	var missing []string
	if c.ProtocolVersion < requirement.MinProtocolVersion {
		missing = append(missing, "协议版本")
	}
	if c.ValveCount < requirement.RequiredValves {
		missing = append(missing, "阀门数量")
	}
	if c.MinSampleSeconds > requirement.MaxSampleSeconds {
		missing = append(missing, "采样频率")
	}
	set := map[string]bool{}
	for _, value := range c.Features {
		set[value] = true
	}
	for _, value := range requirement.Features {
		if !set[value] {
			missing = append(missing, value)
		}
	}
	sort.Strings(missing)
	return len(missing) == 0, missing
}

type CapabilityRequirement struct {
	MinProtocolVersion int      `json:"min_protocol_version"`
	RequiredValves     int      `json:"required_valves"`
	MaxSampleSeconds   int      `json:"max_sample_seconds"`
	Features           []string `json:"features"`
}
