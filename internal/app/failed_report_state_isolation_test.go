package app

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"yunbian-xunhang/internal/clock"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/gateway"
	"yunbian-xunhang/internal/store"
)

func TestFailedReportDoesNotMutateConfigurationState(t *testing.T) {
	now := time.Date(2026, 8, 27, 8, 0, 0, 0, time.UTC)
	farmID, fieldID := domain.ID("farm_test"), domain.ID("field_test")
	deviceID, commandID := domain.ID("dev_test"), domain.ID("cmd_test")
	stableVersion, rejectedVersion := domain.ID("ver_stable"), domain.ID("ver_rejected")
	leaseUntil := now.Add(time.Minute)

	state := store.NewState()
	state.Devices[deviceID] = domain.Device{
		Metadata: domain.Metadata{ID: deviceID, Revision: 1, CreatedAt: now, UpdatedAt: now},
		FarmID: farmID, FieldID: fieldID, Serial: "controller-01", Name: "一号控制器",
		Kind: domain.DeviceController, Status: domain.DeviceOnline,
		ExpectedVersionID: stableVersion, AppliedVersionID: stableVersion, AppliedDigest: "stable-digest",
	}
	state.Commands[commandID] = domain.Command{
		Metadata: domain.Metadata{ID: commandID, Revision: 1, CreatedAt: now, UpdatedAt: now},
		FarmID: farmID, DeviceID: deviceID, TargetVersionID: rejectedVersion,
		Kind: domain.CommandApply, Status: domain.CommandLeased, IdempotencyKey: "apply-rejected-version",
		Attempt: 1, MaxAttempts: 5, NextAttemptAt: now, LeaseOwner: "worker-1", LeaseUntil: &leaseUntil,
	}
	repo := store.NewMemoryRepository(state, nil)
	application := New(repo, clock.NewFixed(now), gateway.NewSimulator(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	report, err := domain.NewDeviceReport(deviceID, commandID, 42, "report-rejected-version", domain.ReportFailed, now, now)
	if err != nil {
		t.Fatal(err)
	}
	report.AppliedVersionID = rejectedVersion
	report.AppliedDigest = "partial-write-digest"
	report.Reason = "设备拒绝配置"

	if _, err := application.ReceiveReport(context.Background(), report); err != nil {
		t.Fatalf("ReceiveReport() error = %v", err)
	}
	if created, _, err := application.ScanDrifts(context.Background()); err != nil {
		t.Fatalf("ScanDrifts() error = %v", err)
	} else if created != 0 {
		t.Fatalf("failed report created %d false drift records", created)
	}

	err = repo.View(context.Background(), func(view store.View) error {
		device, err := view.Device(deviceID)
		if err != nil {
			return err
		}
		if device.AppliedVersionID != stableVersion || device.AppliedDigest != "stable-digest" {
			t.Fatalf("failed report changed applied state: version=%q digest=%q", device.AppliedVersionID, device.AppliedDigest)
		}
		if device.ExpectedVersionID != stableVersion {
			t.Fatalf("failed report changed expected version to %q", device.ExpectedVersionID)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
