package domain

import (
	"fmt"
	"regexp"
	"strings"
)

// IntentPlanStep is the analyst's advisory plan input. The host assigns
// lifecycle state and execution IDs; the model cannot claim completion.
type IntentPlanStep struct {
	ID                 string   `json:"id"`
	Task               string   `json:"task"`
	DependsOn          []string `json:"depends_on"`
	AcceptanceCriteria []string `json:"acceptance_criteria"`
	Agent              string   `json:"agent,omitempty"`
}

var planIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)

// ValidateIntentPlan rejects oversized, ambiguous or cyclic plans before they
// can gate execution. An absent plan preserves legacy and bypassed analysis.
func ValidateIntentPlan(steps []IntentPlanStep) error {
	if len(steps) > 64 {
		return fmt.Errorf("too many steps")
	}
	ids := make(map[string]int, len(steps))
	for i, step := range steps {
		if !planIDPattern.MatchString(step.ID) || strings.TrimSpace(step.Task) == "" || len(step.Task) > 4096 || len(step.Agent) > 128 {
			return fmt.Errorf("invalid step %d", i)
		}
		if _, exists := ids[step.ID]; exists {
			return fmt.Errorf("duplicate step %q", step.ID)
		}
		if len(step.DependsOn) > 64 || len(step.AcceptanceCriteria) > 16 {
			return fmt.Errorf("step %q exceeds bounds", step.ID)
		}
		for _, criterion := range step.AcceptanceCriteria {
			if strings.TrimSpace(criterion) == "" || len(criterion) > 1024 {
				return fmt.Errorf("invalid criterion in %q", step.ID)
			}
		}
		ids[step.ID] = i
	}
	color := make([]uint8, len(steps))
	var visit func(int) error
	visit = func(i int) error {
		if color[i] == 1 {
			return fmt.Errorf("cycle at %q", steps[i].ID)
		}
		if color[i] == 2 {
			return nil
		}
		color[i] = 1
		seen := make(map[string]bool, len(steps[i].DependsOn))
		for _, dep := range steps[i].DependsOn {
			j, ok := ids[dep]
			if !ok || seen[dep] {
				return fmt.Errorf("unknown or duplicate dependency %q", dep)
			}
			seen[dep] = true
			if err := visit(j); err != nil {
				return err
			}
		}
		color[i] = 2
		return nil
	}
	for i := range steps {
		if err := visit(i); err != nil {
			return err
		}
	}
	return nil
}
