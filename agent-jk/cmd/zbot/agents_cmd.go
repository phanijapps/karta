package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	c "zbot/daemon/apiclient"
)

func newAgentsCmd(api apiProvider) *cobra.Command {
	cmd := &cobra.Command{Use: "agents", Short: "Declarative agent definitions (GET /api/agents)"}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "One line per defined agent (name, workspace ward/folder, model, steps, depth)",
		Args:  cobra.NoArgs,
		RunE: runE(api, func(ctx context.Context, cmd *cobra.Command, _ []string, a API) error {
			list, err := a.ListAgents(ctx)
			if err != nil {
				return err
			}
			w := out(cmd)
			if _, err := fmt.Fprintln(w, "AGENT\tWORKSPACE\tMODEL\tSTEPS\tDEPTH\tDESCRIPTION"); err != nil {
				return err
			}
			for _, ag := range list.Agents {
				ws := "-"
				if ag.Ward != nil && *ag.Ward != "" {
					ws = "ward:" + *ag.Ward
				} else if ag.Folder != nil && *ag.Folder != "" {
					ws = "folder:" + *ag.Folder
				}
				steps := "-"
				if ag.MaxSteps != nil && *ag.MaxSteps > 0 {
					steps = fmt.Sprintf("%d", *ag.MaxSteps)
				}
				depth := 0
				if ag.MaxDepth != nil {
					depth = *ag.MaxDepth
				}
				desc := strings.Join(strings.Fields(strv(ag.Description)), " ")
				if runes := []rune(desc); len(runes) > 72 {
					desc = string(runes[:72]) + "…"
				}
				_, _ = fmt.Fprintf(w, "$%s\t%s\t%s\t%s\t%d\t%s\n", ag.Name, ws, strv(ag.Model), steps, depth, desc)
			}
			return w.Flush()
		}),
	})
	return cmd
}

func newSendCmd(api apiProvider) *cobra.Command {
	var sessionID, modelRef string
	cmd := &cobra.Command{
		Use:   "send <message...>",
		Short: "Send a message or `$<agent> <prompt>` command and stream the reply (POST /api/chat/send)",
		Args:  cobra.MinimumNArgs(1),
		RunE: runE(api, func(ctx context.Context, cmd *cobra.Command, args []string, a API) error {
			text := strings.TrimSpace(strings.Join(args, " "))
			if text == "" {
				return usageError{fmt.Errorf("message must not be empty")}
			}
			model := strings.TrimSpace(modelRef)
			if model == "" {
				var err error
				model, err = a.FirstModel(ctx)
				if err != nil {
					return err
				}
			}
			sid := strings.TrimSpace(sessionID)
			if sid == "" {
				sid = "default"
			}
			frames, errs, cancel, err := a.StreamChat(ctx, model, sid, text)
			if err != nil {
				return err
			}
			defer cancel()
			wroteDelta := false
			var exchangeErrCode, exchangeErr string
			var fallbackText string
			for f := range frames {
				switch f.Event {
				case "chat_delta":
					var d c.ChatDelta
					if json.Unmarshal([]byte(f.Data), &d) == nil && d.Kind == c.Content && d.Text != "" {
						if _, err := fmt.Fprint(cmd.OutOrStdout(), d.Text); err != nil {
							return err
						}
						wroteDelta = true
					}
				case "chat_exchange":
					var ex c.ChatExchange
					if json.Unmarshal([]byte(f.Data), &ex) == nil {
						if ex.Error != nil && ex.Error.Message != "" {
							exchangeErr = ex.Error.Message
							exchangeErrCode = string(ex.Error.Code)
						}
						for i := len(ex.Messages) - 1; i >= 0; i-- {
							if string(ex.Messages[i].Role) == "assistant" && ex.Messages[i].Content != "" {
								fallbackText = ex.Messages[i].Content
								break
							}
						}
					}
				}
			}
			if serr := <-errs; serr != nil {
				return serr
			}
			if !wroteDelta && fallbackText != "" {
				if _, err := fmt.Fprint(cmd.OutOrStdout(), fallbackText); err != nil {
					return err
				}
				wroteDelta = true
			}
			if wroteDelta {
				if _, err := fmt.Fprintln(cmd.OutOrStdout()); err != nil {
					return err
				}
			}
			if exchangeErr != "" {
				code := exchangeErrCode
				if code == "" {
					code = "exchange_error"
				}
				return &APIError{Code: code, Message: exchangeErr}
			}
			return nil
		}),
	}
	cmd.Flags().StringVar(&sessionID, "session", "default", "session id (default: default)")
	cmd.Flags().StringVar(&modelRef, "model", "", "provider/model-id (default: first model in catalog)")
	return cmd
}
