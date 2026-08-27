package store

import "yunbian-xunhang/internal/domain"

type stateView struct{ state *State }

func (v *stateView) State() *State { return v.state }

func (v *stateView) Farm(id domain.ID) (domain.Farm, error) {
	value, ok := v.state.Farms[id]
	if !ok {
		return domain.Farm{}, notFound("农场", id)
	}
	return value, nil
}
func (v *stateView) Field(id domain.ID) (domain.Field, error) {
	value, ok := v.state.Fields[id]
	if !ok {
		return domain.Field{}, notFound("地块", id)
	}
	return value, nil
}
func (v *stateView) Device(id domain.ID) (domain.Device, error) {
	value, ok := v.state.Devices[id]
	if !ok {
		return domain.Device{}, notFound("设备", id)
	}
	return value, nil
}
func (v *stateView) Template(id domain.ID) (domain.Template, error) {
	value, ok := v.state.Templates[id]
	if !ok {
		return domain.Template{}, notFound("模板", id)
	}
	return value, nil
}
func (v *stateView) TemplateVersion(id domain.ID) (domain.TemplateVersion, error) {
	for _, template := range v.state.Templates {
		for _, version := range template.Versions {
			if version.ID == id {
				return version, nil
			}
		}
	}
	return domain.TemplateVersion{}, notFound("模板版本", id)
}
func (v *stateView) Rollout(id domain.ID) (domain.Rollout, error) {
	value, ok := v.state.Rollouts[id]
	if !ok {
		return domain.Rollout{}, notFound("发布", id)
	}
	return value, nil
}
func (v *stateView) Command(id domain.ID) (domain.Command, error) {
	value, ok := v.state.Commands[id]
	if !ok {
		return domain.Command{}, notFound("命令", id)
	}
	return value, nil
}
func (v *stateView) WeatherEvent(id domain.ID) (domain.WeatherEvent, error) {
	value, ok := v.state.WeatherEvents[id]
	if !ok {
		return domain.WeatherEvent{}, notFound("天气事件", id)
	}
	return value, nil
}
func (v *stateView) Drift(id domain.ID) (domain.Drift, error) {
	value, ok := v.state.Drifts[id]
	if !ok {
		return domain.Drift{}, notFound("漂移", id)
	}
	return value, nil
}
func (v *stateView) Schedule(id domain.ID) (domain.IrrigationSchedule, error) {
	value, ok := v.state.Schedules[id]
	if !ok {
		return domain.IrrigationSchedule{}, notFound("调度", id)
	}
	return value, nil
}
func notFound(kind string, id domain.ID) error {
	return domain.WithDetail(domain.NewError(domain.CodeNotFound, kind+"不存在"), "id", id.String())
}

type stateTx struct{ stateView }

func (tx *stateTx) AppendAudit(event domain.AuditEvent) {
	tx.state.Audits = append(tx.state.Audits, event)
}
func (tx *stateTx) CheckRevision(actual, expected domain.Revision) error {
	if expected > 0 && actual != expected {
		return domain.WithDetail(domain.NewError(domain.CodeRevisionConflict, "资源已被其他操作修改"), "actual_revision", revisionString(actual))
	}
	return nil
}

func revisionString(value domain.Revision) string {
	if value == 0 {
		return "0"
	}
	buf := make([]byte, 0, 20)
	current := int64(value)
	for current > 0 {
		buf = append(buf, byte('0'+current%10))
		current /= 10
	}
	for left, right := 0, len(buf)-1; left < right; left, right = left+1, right-1 {
		buf[left], buf[right] = buf[right], buf[left]
	}
	return string(buf)
}
