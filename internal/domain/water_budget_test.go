package domain

import "testing"

func TestWaterBudgetRejectsExcess(t *testing.T) {
	decision := EvaluateWaterBudget(10, 100, 800, 250)
	if decision.Allowed {
		t.Fatal("超预算请求不应允许")
	}
	if decision.RemainingLiters != 200 {
		t.Fatalf("remaining=%v", decision.RemainingLiters)
	}
}
func TestWaterBudgetAllowsWithinLimit(t *testing.T) {
	decision := EvaluateWaterBudget(10, 100, 200, 250)
	if !decision.Allowed {
		t.Fatal(decision.Reason)
	}
	if decision.RemainingLiters != 550 {
		t.Fatalf("remaining=%v", decision.RemainingLiters)
	}
}
