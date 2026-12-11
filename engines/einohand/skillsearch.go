package einohand

import (
	"context"
	"encoding/json"
	"fmt"

	"zbot/shard/engine/registry"
	"zbot/zh/domain"
)

// `karta skill search QUERY` (35): the session's skills ranked by a term's
// presence per field (name, description and the two semantic fields 35b's
// writer fills) times a smoothed IDF — the way to a skill no row of the
// first prompt matches, and to the rows it left out. The top eight; the
// rest are counted.
type skillSearchTool struct {
	rows func() []registry.SkillEntry
}

// SkillSearchName is the inner name on rows and frames.
const SkillSearchName = "skill_search"

func (t *skillSearchTool) Name() string { return SkillSearchName }

func (t *skillSearchTool) Def() domain.Def {
	return domain.Def{Name: SkillSearchName, Description: "Search the skills this run may read by meaning — name, description, what it is for — and list the matches (name, description, path); read one with the shell", ParamsJSON: `{"type":"object","properties":{"query":{"type":"string","description":"what the task needs, in a few words"}},"required":["query"]}`}
}

func (t *skillSearchTool) Exec(_ context.Context, argsJSON string) domain.Result {
	var args struct{ Query string }
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return domain.Result{Err: fmt.Errorf("skill_search: %w", err)}
	}
	if args.Query == "" {
		return domain.Result{Err: fmt.Errorf("skill_search: query is required")}
	}
	var entries []registry.SkillEntry
	if t.rows != nil {
		entries = t.rows()
	}
	hits := registry.Search(entries, args.Query)
	more := 0
	if len(hits) > 8 {
		more = len(hits) - 8
		hits = hits[:8]
	}
	if len(hits) == 0 {
		return domain.Result{Output: "No skill matches " + fmt.Sprintf("%q", args.Query) + ". `karta skill list` lists them all.\n"}
	}
	out := registry.PlainRows(hits)
	if more > 0 {
		out += fmt.Sprintf("… and %d more matched: `karta skill list` lists them all.\n", more)
	}
	return domain.Result{Output: out}
}
