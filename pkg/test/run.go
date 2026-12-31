// SPDX-FileCopyrightText: The RamenDR authors
// SPDX-License-Identifier: Apache-2.0

package test

import (
	"github.com/ramendr/ramenctl/pkg/command"
	"github.com/ramendr/ramenctl/pkg/console"
	"github.com/ramendr/ramenctl/pkg/testing"
)

// RunOptions are the options for the test run command.
type RunOptions struct {
	command.Options

	// Flow is the name of the configured flow to run. If empty, the default full flow is used.
	Flow string
}

func Run(opts RunOptions) error {
	cfg, err := readConfig(opts.ConfigFile)
	if err != nil {
		return console.Failed(err)
	}

	flow, err := resolveFlow(cfg, opts.Flow)
	if err != nil {
		return console.Failed(err)
	}

	cmd, err := command.New("test-run", cfg.Clusters, opts.Options)
	if err != nil {
		return console.Failed(err)
	}
	defer cmd.Close()

	test := newCommand(cmd, cfg, testing.Backend{}, flow)
	if err := test.Run(); err != nil {
		return console.Failed(err)
	}

	return nil
}
