package domain

import (
	"testing"
	"time"
)

func TestCommandLeaseAndRetry(t *testing.T) {
	now := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	command, err := NewCommand(NewID("farm"), NewID("dev"), CommandApply, "rollout:test:device:001", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Lease("worker-1", 30*time.Second, now); err != nil {
		t.Fatal(err)
	}
	if err := command.Fail("worker-2", "网络暂时不可达", true, now); err == nil {
		t.Fatal("其他工作器不应提交结果")
	}
	if err := command.Fail("worker-1", "网络暂时不可达", true, now); err != nil {
		t.Fatal(err)
	}
	if command.Status != CommandRetryWait {
		t.Fatalf("状态=%s", command.Status)
	}
	if !command.NextAttemptAt.Equal(now.Add(time.Second)) {
		t.Fatalf("重试时间=%v", command.NextAttemptAt)
	}
}
func TestRetryDelayIsBounded(t *testing.T) {
	if got := RetryDelay(30); got != 2*time.Minute {
		t.Fatalf("got %v", got)
	}
}
