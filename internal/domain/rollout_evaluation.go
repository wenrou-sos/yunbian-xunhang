package domain

import "time"

type EvaluationDecision string

const (
	DecisionWait     EvaluationDecision = "wait"
	DecisionAdvance  EvaluationDecision = "advance"
	DecisionPause    EvaluationDecision = "pause"
	DecisionComplete EvaluationDecision = "complete"
)

type RolloutEvaluation struct {
	Decision        EvaluationDecision `json:"decision"`
	Reason          string             `json:"reason"`
	WaveNumber      int                `json:"wave_number"`
	SuccessRate     float64            `json:"success_rate"`
	FailureRate     float64            `json:"failure_rate"`
	Pending         int                `json:"pending"`
	ObservationEnds *time.Time         `json:"observation_ends,omitempty"`
}

func EvaluateRollout(rollout Rollout, now time.Time, weatherBlocked bool) RolloutEvaluation {
	evaluation := RolloutEvaluation{
		Decision:   DecisionWait,
		Reason:     "发布状态尚不允许推进",
		WaveNumber: rollout.CurrentWave,
	}
	if rollout.Status != RolloutRunning {
		return evaluation
	}
	if weatherBlocked {
		evaluation.Decision = DecisionPause
		evaluation.Reason = "天气保护规则阻止继续发布"
		return evaluation
	}
	if rollout.CurrentWave < 1 || rollout.CurrentWave > len(rollout.Waves) {
		evaluation.Decision = DecisionPause
		evaluation.Reason = "发布批次游标无效"
		return evaluation
	}
	wave := rollout.Waves[rollout.CurrentWave-1]
	evaluation.Pending = wave.Pending
	evaluation.FailureRate = wave.FailureRate()
	total := wave.Succeeded + wave.Failed
	if total > 0 {
		evaluation.SuccessRate = float64(wave.Succeeded) / float64(total)
	}
	if wave.FailureRate() > wave.MaxFailureRate {
		evaluation.Decision = DecisionPause
		evaluation.Reason = "当前批次失败率超过安全阈值"
		return evaluation
	}
	if wave.Pending > 0 {
		evaluation.Reason = "等待当前批次设备完成"
		return evaluation
	}
	if wave.Status != WaveObserving || wave.ObservedAt == nil {
		evaluation.Reason = "等待批次进入观察期"
		return evaluation
	}
	ends := wave.ObservedAt.Add(time.Duration(wave.ObservationSeconds) * time.Second)
	evaluation.ObservationEnds = &ends
	if now.Before(ends) {
		evaluation.Reason = "批次仍在安全观察窗口内"
		return evaluation
	}
	if rollout.CurrentWave == len(rollout.Waves) {
		evaluation.Decision = DecisionComplete
		evaluation.Reason = "全部批次达到完成条件"
		return evaluation
	}
	evaluation.Decision = DecisionAdvance
	evaluation.Reason = "当前批次满足推进条件"
	return evaluation
}
