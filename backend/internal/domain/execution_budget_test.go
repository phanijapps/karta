package domain

import "testing"

func TestGoalExecutionBudgetPrecedenceAndBounds(t *testing.T) {
	defaults := GoalExecutionBudget{GoalTimeoutMS: 1000, ChildTimeoutMS: 500, ModelTimeoutMS: 300, RetrievalTimeoutMS: 100, RetrievalAttemptsPerHost: 2}
	resolved := defaults.Override(GoalExecutionBudget{ChildTimeoutMS: 200, ModelTimeoutMS: 150, MaxModelCalls: 10})
	if resolved.GoalTimeoutMS != 1000 || resolved.ChildTimeoutMS != 200 || resolved.ModelTimeoutMS != 150 || resolved.RetrievalTimeoutMS != 100 || resolved.MaxModelCalls != 10 {
		t.Fatalf("override lost defaults: %+v", resolved)
	}
	for _, invalid := range []GoalExecutionBudget{{GoalTimeoutMS: -1}, {ModelTimeoutMS: 3_600_001}, {RetrievalAttemptsPerHost: 11}, {MaxModelCalls: 1001}} {
		if invalid.Validate() == nil {
			t.Fatalf("accepted invalid budget: %+v", invalid)
		}
	}
}
