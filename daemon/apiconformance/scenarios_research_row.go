package apiconformance

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// analysisBypassedRow (28) opens a fresh events stream for a finished
// session and reads its replay: the Timeline must carry an
// `analysis_bypassed` row whose reason names no pre-run analyst — the durable
// record, not the scenario's own log line.
func analysisBypassedRow(ctx context.Context, d *Driver, sessionID string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	frames, errs, stop, err := d.Stream(ctx, sessionID)
	if err != nil {
		return err
	}
	defer stop()
	replayed := false
	bypassed := false
	for f := range frames {
		if f.Event == "analysis_bypassed" {
			var payload struct {
				IntentAnalysis struct {
					Status string `json:"status"`
					Reason string `json:"reason"`
				} `json:"intent_analysis"`
			}
			if err := json.Unmarshal([]byte(f.Data), &payload); err != nil {
				return fmt.Errorf("analysis_bypassed frame: %w", err)
			}
			if payload.IntentAnalysis.Status != "bypassed" || !strings.Contains(payload.IntentAnalysis.Reason, "the model picks its own ward") {
				return fmt.Errorf("analysis_bypassed frame = %s", f.Data)
			}
			bypassed = true
		}
		if f.Event == "replay_done" {
			replayed = true
			break
		}
	}
	if !replayed {
		select {
		case err := <-errs:
			if err != nil {
				return fmt.Errorf("the events stream ended before replay_done: %w", err)
			}
		default:
		}
		return fmt.Errorf("the events stream closed before replay_done")
	}
	if !bypassed {
		return fmt.Errorf("the session's replay carries no analysis_bypassed row")
	}
	return nil
}
