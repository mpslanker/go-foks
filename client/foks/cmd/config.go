// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package cmd

import (
	"fmt"

	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/spf13/cobra"
)

func configCmd(m libclient.MetaContext) *cobra.Command {
	top := &cobra.Command{
		Use:          "config",
		Short:        "show config paths",
		Long:         `Show configuration directory or home path used by this client.`,
		SilenceUsage: true,
	}
	configPath(m, top)
	configHome(m, top)
	return top
}

func configPath(m libclient.MetaContext, top *cobra.Command) {
	cmd := &cobra.Command{
		Use:          "path",
		Short:        "print config directory path",
		Long:         `Print the path to the configuration directory (e.g. where config.jsonnet and DB files live).`,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runConfigPath(m, args)
		},
	}
	top.AddCommand(cmd)
}

func runConfigPath(m libclient.MetaContext, args []string) error {
	if len(args) != 0 {
		return core.BadArgsError("path takes no arguments")
	}
	dir, err := m.G().Cfg().HomeFinder().ConfigDir()
	if err != nil {
		return err
	}
	fmt.Println(dir)
	return nil
}

func configHome(m libclient.MetaContext, top *cobra.Command) {
	cmd := &cobra.Command{
		Use:          "home",
		Short:        "print home directory path",
		Long:         `Print the home directory path used by this client (e.g. for XDG or platform-specific config).`,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runConfigHome(m, args)
		},
	}
	top.AddCommand(cmd)
}

func runConfigHome(m libclient.MetaContext, args []string) error {
	if len(args) != 0 {
		return core.BadArgsError("home takes no arguments")
	}
	dir, err := m.G().Cfg().HomeFinder().Home(false)
	if err != nil {
		return err
	}
	fmt.Println(dir)
	return nil
}

func init() {
	AddCmd(configCmd)
}
