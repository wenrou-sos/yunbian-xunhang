package domain

import "time"

type DeviceKind string

const (
	DeviceController DeviceKind = "controller"
	DeviceSensor     DeviceKind = "sensor"
)

type DeviceStatus string

const (
	DeviceOnline  DeviceStatus = "online"
	DeviceOffline DeviceStatus = "offline"
	DeviceRetired DeviceStatus = "retired"
)

type Device struct {
	Metadata
	FarmID             ID           `json:"farm_id"`
	FieldID            ID           `json:"field_id"`
	Serial             string       `json:"serial"`
	Name               string       `json:"name"`
	Kind               DeviceKind   `json:"kind"`
	Status             DeviceStatus `json:"status"`
	Capabilities       Capabilities `json:"capabilities"`
	ExpectedVersionID  ID           `json:"expected_version_id,omitempty"`
	AppliedVersionID   ID           `json:"applied_version_id,omitempty"`
	AppliedDigest      string       `json:"applied_digest,omitempty"`
	LastHeartbeatAt    *time.Time   `json:"last_heartbeat_at,omitempty"`
	LastReportSequence uint64       `json:"last_report_sequence"`
}

func NewDevice(farmID, fieldID ID, serial, name string, kind DeviceKind, capabilities Capabilities, now time.Time) (Device, error) {
	if farmID.Empty() || fieldID.Empty() {
		return Device{}, NewError(CodeInvalid, "农场和地块标识不能为空")
	}
	serial, err := CleanText(serial, 4, 64, "设备序列号")
	if err != nil {
		return Device{}, err
	}
	name, err = CleanText(name, 2, 60, "设备名称")
	if err != nil {
		return Device{}, err
	}
	if kind != DeviceController && kind != DeviceSensor {
		return Device{}, NewError(CodeInvalid, "设备类型无效")
	}
	if err := capabilities.Validate(); err != nil {
		return Device{}, err
	}
	return Device{Metadata: NewMetadata("dev", now), FarmID: farmID, FieldID: fieldID, Serial: serial, Name: name, Kind: kind, Status: DeviceOffline, Capabilities: capabilities}, nil
}

func (d *Device) Heartbeat(sequence uint64, at time.Time) error {
	if d.Status == DeviceRetired {
		return NewError(CodeInvalidState, "退役设备不能发送心跳")
	}
	if sequence <= d.LastReportSequence {
		return NewError(CodeConflict, "设备回报序号不是最新值")
	}
	at = at.UTC()
	d.LastReportSequence = sequence
	d.LastHeartbeatAt = &at
	d.Status = DeviceOnline
	d.Touch(at)
	return nil
}

func (d *Device) MarkOffline(now time.Time) {
	if d.Status != DeviceRetired {
		d.Status = DeviceOffline
		d.Touch(now)
	}
}

func (d *Device) Retire(now time.Time) error {
	if d.Status == DeviceRetired {
		return NewError(CodeInvalidState, "设备已经退役")
	}
	d.Status = DeviceRetired
	d.Touch(now)
	return nil
}

func (d Device) HasDrift() bool {
	return !d.ExpectedVersionID.Empty() && (d.ExpectedVersionID != d.AppliedVersionID || d.AppliedDigest == "")
}
