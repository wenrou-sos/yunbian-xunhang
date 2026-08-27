package store

import (
	"fmt"
	"yunbian-xunhang/internal/domain"
)

func ValidateIntegrity(state *State) error {
	if state.SchemaVersion != CurrentSchemaVersion {
		return fmt.Errorf("模式版本不一致: %d", state.SchemaVersion)
	}
	serials := map[string]domain.ID{}
	for id, field := range state.Fields {
		if _, ok := state.Farms[field.FarmID]; !ok {
			return fmt.Errorf("地块 %s 引用不存在的农场", id)
		}
	}
	for id, device := range state.Devices {
		if _, ok := state.Farms[device.FarmID]; !ok {
			return fmt.Errorf("设备 %s 引用不存在的农场", id)
		}
		field, ok := state.Fields[device.FieldID]
		if !ok {
			return fmt.Errorf("设备 %s 引用不存在的地块", id)
		}
		if field.FarmID != device.FarmID {
			return fmt.Errorf("设备 %s 跨农场引用地块", id)
		}
		if other, exists := serials[device.Serial]; exists {
			return fmt.Errorf("设备 %s 与 %s 序列号重复", id, other)
		}
		serials[device.Serial] = id
	}
	versions := map[domain.ID]domain.TemplateVersion{}
	for id, template := range state.Templates {
		if _, ok := state.Farms[template.FarmID]; !ok {
			return fmt.Errorf("模板 %s 引用不存在的农场", id)
		}
		for index, version := range template.Versions {
			if version.TemplateID != id || version.Number != index+1 {
				return fmt.Errorf("模板 %s 版本序列无效", id)
			}
			if _, exists := versions[version.ID]; exists {
				return fmt.Errorf("模板版本 %s 重复", version.ID)
			}
			versions[version.ID] = version
		}
	}
	keys := map[string]domain.ID{}
	for id, command := range state.Commands {
		if _, ok := state.Devices[command.DeviceID]; !ok {
			return fmt.Errorf("命令 %s 引用不存在的设备", id)
		}
		if other, exists := keys[command.IdempotencyKey]; exists {
			return fmt.Errorf("命令 %s 与 %s 幂等键重复", id, other)
		}
		keys[command.IdempotencyKey] = id
	}
	for id, rollout := range state.Rollouts {
		if _, ok := versions[rollout.TemplateVersionID]; !ok {
			return fmt.Errorf("发布 %s 引用不存在的模板版本", id)
		}
		for _, target := range rollout.Targets {
			if _, ok := state.Devices[target.DeviceID]; !ok {
				return fmt.Errorf("发布 %s 引用不存在的设备", id)
			}
		}
	}
	return nil
}
