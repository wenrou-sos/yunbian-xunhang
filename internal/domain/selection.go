package domain

import "sort"

type TargetSelection struct {
	FarmID     ID   `json:"farm_id"`
	FieldIDs   []ID `json:"field_ids"`
	DeviceIDs  []ID `json:"device_ids"`
	OnlyOnline bool `json:"only_online"`
}

type ExcludedTarget struct {
	DeviceID ID       `json:"device_id"`
	Reason   string   `json:"reason"`
	Missing  []string `json:"missing,omitempty"`
}

type SelectionResult struct {
	Included []Device         `json:"included"`
	Excluded []ExcludedTarget `json:"excluded"`
}

func SelectTargets(devices []Device, selection TargetSelection, requirement CapabilityRequirement) SelectionResult {
	fields := map[ID]bool{}
	for _, id := range selection.FieldIDs {
		fields[id] = true
	}
	explicit := map[ID]bool{}
	for _, id := range selection.DeviceIDs {
		explicit[id] = true
	}
	result := SelectionResult{}
	for _, device := range devices {
		if device.FarmID != selection.FarmID || device.Kind != DeviceController {
			continue
		}
		if len(fields) > 0 && !fields[device.FieldID] {
			continue
		}
		if len(explicit) > 0 && !explicit[device.ID] {
			continue
		}
		if device.Status == DeviceRetired {
			result.Excluded = append(result.Excluded, ExcludedTarget{DeviceID: device.ID, Reason: "设备已退役"})
			continue
		}
		if selection.OnlyOnline && device.Status != DeviceOnline {
			result.Excluded = append(result.Excluded, ExcludedTarget{DeviceID: device.ID, Reason: "设备不在线"})
			continue
		}
		if ok, missing := device.Capabilities.Supports(requirement); !ok {
			result.Excluded = append(result.Excluded, ExcludedTarget{DeviceID: device.ID, Reason: "设备能力不匹配", Missing: missing})
			continue
		}
		result.Included = append(result.Included, device)
	}
	sort.Slice(result.Included, func(i, j int) bool { return result.Included[i].ID < result.Included[j].ID })
	sort.Slice(result.Excluded, func(i, j int) bool { return result.Excluded[i].DeviceID < result.Excluded[j].DeviceID })
	return result
}
