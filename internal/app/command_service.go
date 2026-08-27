package app

import (
	"context"
	"time"
	"yunbian-xunhang/internal/domain"
	"yunbian-xunhang/internal/gateway"
	"yunbian-xunhang/internal/store"
)

func (a *App) LeaseCommands(ctx context.Context, worker string, limit int) ([]domain.Command, error) {
	now := a.Clock.Now()
	var result []domain.Command
	err := a.Repo.Update(ctx, func(tx store.Tx) error {
		for _, candidate := range store.DueCommands(tx.State(), now, limit) {
			command, err := tx.Command(candidate.ID)
			if err != nil {
				return err
			}
			if err := command.Lease(worker, 30*time.Second, now); err != nil {
				continue
			}
			tx.State().Commands[command.ID] = command
			result = append(result, command)
		}
		return nil
	})
	return result, err
}

func (a *App) DispatchCommands(ctx context.Context, worker string, limit int) (int, error) {
	leased, err := a.LeaseCommands(ctx, worker, limit)
	if err != nil {
		return 0, err
	}
	// dispatchCtx 保留值与日志，但剥离取消信号：已进入网关的命令必须能完成
	// 状态转换（标记已发送/确认或失败），避免遗留 leased 半成品。
	dispatchCtx := gateway.DetachedContext(ctx)
	count := 0
	for _, command := range leased {
		// 在发起新的网关调用前检查取消：维护窗口开始后不再下发新指令。
		// 已经在途的 Send 由网关幂等性与上面的 dispatchCtx 兜底完成。
		if err := ctx.Err(); err != nil {
			return count, err
		}
		result, sendErr := a.Gateway.Send(ctx, command)
		if sendErr != nil {
			if err := ctx.Err(); err != nil {
				// 调用方取消导致的传输中断不应重试，保持已发送命令状态一致后退出。
				return count, err
			}
			_ = a.failCommand(dispatchCtx, command.ID, worker, sendErr.Error(), true)
			continue
		}
		if !result.Accepted {
			_ = a.failCommand(dispatchCtx, command.ID, worker, result.Message, result.Retryable)
			continue
		}
		if err := a.markSentAndAcknowledge(dispatchCtx, command.ID, worker); err == nil {
			count++
		}
	}
	return count, nil
}

func (a *App) failCommand(ctx context.Context, id domain.ID, worker, message string, retryable bool) error {
	now := a.Clock.Now()
	return a.Repo.Update(ctx, func(tx store.Tx) error {
		command, err := tx.Command(id)
		if err != nil {
			return err
		}
		if err := command.Fail(worker, message, retryable, now); err != nil {
			return err
		}
		tx.State().Commands[id] = command
		return nil
	})
}

func (a *App) markSentAndAcknowledge(ctx context.Context, id domain.ID, worker string) error {
	now := a.Clock.Now()
	return a.Repo.Update(ctx, func(tx store.Tx) error {
		command, err := tx.Command(id)
		if err != nil {
			return err
		}
		if err := command.MarkSent(worker, now); err != nil {
			return err
		}
		if err := command.Acknowledge(now); err != nil {
			return err
		}
		tx.State().Commands[id] = command
		if !command.RolloutID.Empty() {
			rollout, err := tx.Rollout(command.RolloutID)
			if err == nil {
				updateWaveStats(&rollout, command.DeviceID, true, now)
				tx.State().Rollouts[rollout.ID] = rollout
			}
		}
		return nil
	})
}

func updateWaveStats(rollout *domain.Rollout, deviceID domain.ID, success bool, now time.Time) {
	for index := range rollout.Waves {
		wave := &rollout.Waves[index]
		for _, target := range wave.DeviceIDs {
			if target != deviceID {
				continue
			}
			if wave.Pending > 0 {
				wave.Pending--
			}
			if success {
				wave.Succeeded++
			} else {
				wave.Failed++
			}
			if wave.Pending == 0 {
				_ = domain.MarkWaveObservation(wave, now)
			}
			return
		}
	}
}

func CommandSummary(state *store.State) map[string]int {
	result := map[string]int{}
	for _, command := range state.Commands {
		result[string(command.Status)]++
	}
	return result
}
