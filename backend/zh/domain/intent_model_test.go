package domain

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestIntentModelProposalsBoundsAndLegacy(t *testing.T) {
	legacy := IntentAnalysisPayload{Status: IntentStatusBypassed}
	b, err := json.Marshal(legacy)
	if err != nil || string(b) != `{"status":"bypassed"}` {
		t.Fatalf("legacy bypass: %s %v", b, err)
	}
	step := []IntentPlanStep{{ID: "research"}}
	valid := []IntentModelProposal{{Agent: "researcher", StepID: "research", Model: "provider/model", Reason: "source work"}}
	if err := ValidateIntentModelProposals(valid, step); err != nil {
		t.Fatal(err)
	}
	if err := ValidateIntentModelProposals(append(valid, valid...), step); err == nil {
		t.Fatal("duplicate assignment accepted")
	}
	valid[0].StepID = "missing"
	if err := ValidateIntentModelProposals(valid, step); err == nil {
		t.Fatal("unknown step accepted")
	}
}

func TestIntentModelProposalsParseAndSanitize(t *testing.T) {
	raw := `{"primary_intent":"research","complexity":"M","execution_strategy":{"approach":"graph"},"ward_recommendation":{"action":"create_new","ward_name":"research"},"plan_steps":[{"id":"find","task":"Find","depends_on":[],"acceptance_criteria":[]}],"model_proposals":[{"agent":"researcher","step_id":"find","model":"p/m","reason":"source work"}]}`
	a, err := ParseIntentAnalysis(raw)
	if err != nil || len(a.ModelProposals) != 1 {
		t.Fatalf("proposal parse: %+v, %v", a, err)
	}
	a, dropped := a.Sanitize(nil, func(string) bool { return false }, nil, nil)
	if len(a.ModelProposals) != 0 || !strings.Contains(strings.Join(dropped, ","), "model_agent:researcher") {
		t.Fatalf("unknown role retained: %+v %v", a.ModelProposals, dropped)
	}
	if _, err := ParseIntentAnalysis(strings.Replace(raw, `"step_id":"find"`, `"step_id":"missing"`, 1)); err == nil {
		t.Fatal("unknown step accepted")
	}
}
