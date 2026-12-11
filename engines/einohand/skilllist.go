package einohand

import (
	"context"

	"zbot/shard/engine/registry"
	"zbot/zh/domain"
)

// `karta skill list` (34, the FreeHand way): the session's skill rows —
// name, description, path — from the index; the model reads a file when a
// task matches. The rows are the composition root's (the user's skills and
// the session's active ward's), supplied per session.
type skillListTool struct {
	rows func() []registry.SkillEntry
}

// SkillListName is the inner name on rows and frames.
const SkillListName = "skill_list"

func (t *skillListTool) Name() string { return SkillListName }

func (t *skillListTool) Def() domain.Def {
	return domain.Def{Name: SkillListName, Description: "List the skills this run may read (name, description, path) — read one with the shell when a task matches its description", ParamsJSON: `{"type":"object","properties":{}}`}
}

func (t *skillListTool) Exec(context.Context, string) domain.Result {
	var entries []registry.SkillEntry
	if t.rows != nil {
		entries = t.rows()
	}
	if registry.PlainRows(entries) == "" {
		return domain.Result{Output: "No skills are indexed for this run.\n"}
	}
	return domain.Result{Output: registry.ListRows(entries)}
}
