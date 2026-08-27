package domain

import "time"

type ReportResult string

const (
	ReportApplied  ReportResult = "applied"
	ReportRejected ReportResult = "rejected"
	ReportFailed   ReportResult = "failed"
)

type DeviceReport struct {
	Metadata
	DeviceID         ID           `json:"device_id"`
	CommandID        ID           `json:"command_id,omitempty"`
	Sequence         uint64       `json:"sequence"`
	IdempotencyKey   string       `json:"idempotency_key"`
	Result           ReportResult `json:"result"`
	AppliedVersionID ID           `json:"applied_version_id,omitempty"`
	AppliedDigest    string       `json:"applied_digest,omitempty"`
	Reason           string       `json:"reason,omitempty"`
	DeviceTime       time.Time    `json:"device_time"`
	ReceivedAt       time.Time    `json:"received_at"`
}

func NewDeviceReport(deviceID, commandID ID, sequence uint64, key string, result ReportResult, deviceTime, receivedAt time.Time) (DeviceReport, error) {
	if deviceID.Empty() || sequence == 0 {
		return DeviceReport{}, NewError(CodeInvalid, "设备标识和回报序号不能为空")
	}
	key, err := CleanText(key, 8, 180, "回报幂等键")
	if err != nil {
		return DeviceReport{}, err
	}
	if result != ReportApplied && result != ReportRejected && result != ReportFailed {
		return DeviceReport{}, NewError(CodeInvalid, "回报结果无效")
	}
	if deviceTime.After(receivedAt.Add(10 * time.Minute)) {
		return DeviceReport{}, NewError(CodeInvalid, "设备时间过度超前")
	}
	return DeviceReport{Metadata: NewMetadata("report", receivedAt), DeviceID: deviceID, CommandID: commandID, Sequence: sequence, IdempotencyKey: key, Result: result, DeviceTime: deviceTime.UTC(), ReceivedAt: receivedAt.UTC()}, nil
}
