package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

// `zbot daemon setup` runs `zbotd --setup` as an attached child — the
// second binary-running command beside `daemon start` (memory-recall-
// embeddings D-MR3, G1 P0): the setup itself lives in the daemon binary,
// which already owns the home, the model and the runtime; the CLI stays
// contract-only (rule 5.5b: no alaya/config import here). The child
// streams its own output and its exit status is ours.

// runSetupChild spawns the daemon binary with --setup; a variable so the
// tests stand in for the child (no daemon, no network).
var runSetupChild = func(cmd *cobra.Command, opts startOpts) error {
	spec := childSpecFor(opts.home, true)
	args := append([]string{"--setup"}, spec.args...)
	c := exec.Command(opts.bin, args...) // never CommandContext: its cancel is SIGKILL
	c.Env = append(os.Environ(), spec.env...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, cmd.OutOrStdout(), cmd.ErrOrStderr()
	if err := c.Start(); err != nil {
		return fmt.Errorf("start %s: %w", opts.bin, err)
	}
	if err := c.Wait(); err != nil {
		return fmt.Errorf("zbotd --setup exited with status %d: %w", exitCode(err), err)
	}
	return nil
}

func newDaemonSetupCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "setup",
		Short: "Run the daemon's one-time setup (the embedding model and its runtime, fetched once under its home — the daemon itself never downloads)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts, err := startOptsFrom(cmd)
			if err != nil {
				return err
			}
			return runSetupChild(cmd, opts)
		},
	}
}
