// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package cmd

import (
	"fmt"

	"github.com/foks-proj/go-foks/client/agent"
	"github.com/foks-proj/go-foks/client/libclient"
	"github.com/foks-proj/go-foks/lib/core"
	proto "github.com/foks-proj/go-foks/proto/lib"
	"github.com/foks-proj/go-foks/proto/lcl"
	"github.com/spf13/cobra"
)

const hostIDPinPrefix = "hostID-pin:"

func hostCmd(m libclient.MetaContext) *cobra.Command {
	top := &cobra.Command{
		Use:          "host",
		Short:        "manage host pins",
		Long:         `Manage host pins (hostname -> host ID) stored locally. Use list to see pinned hosts, unpin to remove a pin after a failed signup or to retry with a different server.`,
		SilenceUsage: true,
	}
	hostList(m, top)
	hostUnpin(m, top)
	return top
}

func hostList(m libclient.MetaContext, top *cobra.Command) {
	cmd := &cobra.Command{
		Use:          "list",
		Short:        "list host pins",
		Long:         `List hostnames the client is currently pinned to. Pinned hosts have a stored host ID used for signup and discovery.`,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runHostList(m, args)
		},
	}
	top.AddCommand(cmd)
}

func runHostList(m libclient.MetaContext, args []string) error {
	if len(args) != 0 {
		return core.BadArgsError("list takes no arguments")
	}
	return quickStartLambda(m, &agent.StartupOpts{}, func(cli lcl.UserClient) error {
		keys, err := m.DbListGlobalKVKeys(libclient.DbTypeHard, core.KVKey(hostIDPinPrefix))
		if err != nil {
			return err
		}
		if len(keys) == 0 {
			fmt.Println("No host pins.")
			return nil
		}
		for _, k := range keys {
			hostname := string(k)[len(hostIDPinPrefix):]
			fmt.Println(hostname)
		}
		return nil
	})
}

func hostUnpin(m libclient.MetaContext, top *cobra.Command) {
	cmd := &cobra.Command{
		Use:          "unpin [hostname]",
		Short:        "remove the host pin for a hostname",
		Long:         `Remove the stored host pin for the given hostname. After unpinning, the next signup or discovery for that hostname can store a new host ID. Useful after a failed signup or when re-standing up a server.`,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runHostUnpin(m, args)
		},
	}
	top.AddCommand(cmd)
}

func runHostUnpin(m libclient.MetaContext, args []string) error {
	if len(args) != 1 {
		return core.BadArgsError("unpin requires exactly one argument: hostname")
	}
	hostname := proto.Hostname(args[0]).Normalize()
	key := core.KVKey(hostIDPinPrefix + hostname.String())
	return quickStartLambda(m, &agent.StartupOpts{}, func(cli lcl.UserClient) error {
		err := m.DbDeleteGlobalKV(libclient.DbTypeHard, key)
		if err != nil {
			return err
		}
		fmt.Printf("Removed host pin for %s\n", hostname.String())
		return nil
	})
}

func init() {
	AddCmd(hostCmd)
}
