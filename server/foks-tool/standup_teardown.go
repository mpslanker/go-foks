// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/containerd/errdefs"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/server/shared"
	"github.com/spf13/cobra"
)

type StandupTeardownCmd struct {
	CLIAppBase
	removeVolume bool
}

func (s *StandupTeardownCmd) CobraConfig() *cobra.Command {
	ret := &cobra.Command{
		Use:   "standup-teardown",
		Short: "Remove standup Docker DB and optionally clear status",
		Long:  `Stop and remove the PostgreSQL container created during standup, optionally remove its volume, and remove standup.status.json. Run from the directory where standup was run (so .env and standup.status.json are present).`,
	}
	ret.Flags().BoolVar(&s.removeVolume, "volume", false, "also remove the database volume (deletes all DB data)")
	return ret
}

func (s *StandupTeardownCmd) CheckArgs(args []string) error {
	if len(args) != 0 {
		return core.BadArgsError("no args allowed")
	}
	return nil
}

func readEnvForTeardown() (instanceID, volumeName string, err error) {
	f, err := os.Open(envFile)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", nil
		}
		return "", "", err
	}
	defer f.Close()
	kv := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		kv[parts[0]] = parts[1]
	}
	if err := scanner.Err(); err != nil {
		return "", "", err
	}
	return kv["INSTANCE_ID"], kv["DB_VOLUME_NAME"], nil
}

func (s *StandupTeardownCmd) Run(m shared.MetaContext) error {
	iid, volName, err := readEnvForTeardown()
	if err != nil {
		return err
	}
	if iid == "" {
		return core.BadArgsError("no .env or INSTANCE_ID not set; run from the directory where standup was run")
	}

	cli, err := client.NewClientWithOpts(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return fmt.Errorf("docker client: %w", err)
	}
	defer cli.Close()

	// Container names are foks-postgres-<iid>-<suffix>
	prefix := dbContainerNamePrefix + "-" + iid + "-"
	list, err := cli.ContainerList(m.Ctx(), container.ListOptions{All: true})
	if err != nil {
		return fmt.Errorf("listing containers: %w", err)
	}
	for _, c := range list {
		for _, n := range c.Names {
			// Names from API often have leading slash
			name := strings.TrimPrefix(n, "/")
			if strings.HasPrefix(name, prefix) {
				m.Infow("stopping container", "id", c.ID, "name", name)
				if err := cli.ContainerStop(m.Ctx(), c.ID, container.StopOptions{}); err != nil {
					m.Warnw("container stop", "id", c.ID, "err", err)
				}
				m.Infow("removing container", "id", c.ID)
				if err := cli.ContainerRemove(m.Ctx(), c.ID, container.RemoveOptions{Force: true}); err != nil {
					return fmt.Errorf("removing container %s: %w", c.ID, err)
				}
				break
			}
		}
	}

	if s.removeVolume && volName != "" {
		m.Infow("removing volume", "name", volName)
		err := cli.VolumeRemove(m.Ctx(), volName, false)
		if err != nil && !errdefs.IsNotFound(err) {
			return fmt.Errorf("removing volume %s: %w", volName, err)
		}
	}

	if err := os.Remove(statusFile); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing %s: %w", statusFile, err)
	}
	m.Infow("removed standup status file", "file", statusFile)
	fmt.Println("Standup teardown complete.")
	return nil
}

func (s *StandupTeardownCmd) SetGlobalContext(g *shared.GlobalContext) {}

func (s *StandupTeardownCmd) TweakOpts(opts *shared.GlobalCLIConfigOpts) {
	opts.SkipConfig = true
	opts.SkipNetwork = true
	opts.NoStartupMsg = true
}

var _ shared.CLIApp = (*StandupTeardownCmd)(nil)

func init() {
	AddCmd(&StandupTeardownCmd{})
}
