package eino

import (
	"context"
	"time"

	"zbot/backend/internal/domain"
	"zbot/backend/internal/tools"
)

func (a *Adapter) newSessionRetrieval(ctx context.Context, sessionID string, budget domain.GoalExecutionBudget) *tools.Retrieval {
	if budget.RetrievalTimeoutMS <= 0 || budget.RetrievalAttemptsPerHost <= 0 {
		return nil
	}
	a.mu.Lock()
	if a.sourceIndexes == nil {
		a.sourceIndexes = make(map[string]*tools.SourceIndex)
	}
	index := a.sourceIndexes[sessionID]
	if index == nil {
		if len(a.sourceIndexes) >= 128 {
			for id, old := range a.sourceIndexes {
				old.Close()
				delete(a.sourceIndexes, id)
				break
			}
		}
		index = tools.NewSourceIndex()
		a.sourceIndexes[sessionID] = index
	}
	a.mu.Unlock()
	reader := tools.NewRetrieval(time.Duration(budget.RetrievalTimeoutMS)*time.Millisecond, budget.RetrievalAttemptsPerHost)
	reader.SetSourceIndex(index)
	reader.SetGoalContext(ctx)
	return reader
}

// DropSourceIndex revokes all cached sources for a cleared or deleted session.
func (a *Adapter) DropSourceIndex(sessionID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if index := a.sourceIndexes[sessionID]; index != nil {
		index.Close()
		delete(a.sourceIndexes, sessionID)
	}
}
