package domain

import "testing"

func TestValidateIntentPlan(t *testing.T) {
	for _, tc := range []struct {
		name  string
		steps []IntentPlanStep
		valid bool
	}{
		{"legacy absent", nil, true},
		{"dependent", []IntentPlanStep{{ID: "a", Task: "find"}, {ID: "b", Task: "write", DependsOn: []string{"a"}}}, true},
		{"duplicate", []IntentPlanStep{{ID: "a", Task: "one"}, {ID: "a", Task: "two"}}, false},
		{"missing dependency", []IntentPlanStep{{ID: "a", Task: "one", DependsOn: []string{"missing"}}}, false},
		{"duplicate dependency", []IntentPlanStep{{ID: "a", Task: "one"}, {ID: "b", Task: "two", DependsOn: []string{"a", "a"}}}, false},
		{"cycle", []IntentPlanStep{{ID: "a", Task: "one", DependsOn: []string{"b"}}, {ID: "b", Task: "two", DependsOn: []string{"a"}}}, false},
		{"empty criterion", []IntentPlanStep{{ID: "a", Task: "one", AcceptanceCriteria: []string{" "}}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateIntentPlan(tc.steps); (err == nil) != tc.valid {
				t.Fatalf("valid=%t, err=%v", tc.valid, err)
			}
		})
	}
}
