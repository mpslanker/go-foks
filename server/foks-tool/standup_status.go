// Copyright (c) 2025 ne43, Inc.
// Licensed under the MIT License. See LICENSE in the project root for details.

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/foks-proj/go-foks/lib/core"
	"github.com/foks-proj/go-foks/server/shared"
	"github.com/spf13/cobra"
)

var standupStageNames = map[StandupStage]string{
	StandupStageNone:             "none",
	StandupStageWriteConfig:      "write-config",
	StandupStageCreateDBVolume:   "create-db-volume",
	StandupStageCreateFoksUser:   "create-foks-user",
	StandupStageInitDB:           "init-db",
	StandupStageGenCAs:           "gen-cas",
	StandupStageMakeHostChain:    "make-host-chain",
	StandupStageMakeFrontendCert: "make-frontend-cert",
	StandupStageMakeBackendCert:  "make-backend-cert",
	StandupStageIssueProbeCert:   "issue-probe-cert",
	StandupStageInitMerkleTree:   "init-merkle-tree",
	StandupStageWritePublicZone:  "write-public-zone",
	StandupStageMakeInviteCode:   "make-invite-code",
	StandupStageGenerateDBKeys:   "generate-db-keys",
	StandupStageWriteDockerYML:   "write-docker-yml",
	StandupStageSetViewership:    "set-viewership",
}

func standupStageString(s StandupStage) string {
	if name, ok := standupStageNames[s]; ok {
		return name
	}
	return fmt.Sprintf("stage-%d", s)
}

func readEnvHostname() (string, error) {
	f, err := os.Open(envFile)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "HOSTNAME=") {
			return strings.TrimPrefix(line, "HOSTNAME="), nil
		}
	}
	return "", scanner.Err()
}

type StandupStatusCmd struct {
	CLIAppBase
}

func (s *StandupStatusCmd) CobraConfig() *cobra.Command {
	return &cobra.Command{
		Use:   "standup-status",
		Short: "Report current standup progress from standup.status.json",
		Long:  `Read standup.status.json and .env in the current directory and report the current standup stage, hostname, and status. Useful after an interrupted standup or to see progress.`,
	}
}

func (s *StandupStatusCmd) CheckArgs(args []string) error {
	if len(args) != 0 {
		return core.BadArgsError("no args allowed")
	}
	return nil
}

func (s *StandupStatusCmd) Run(m shared.MetaContext) error {
	f, err := os.Open(statusFile)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No standup in progress (standup.status.json not found).")
			return nil
		}
		return err
	}
	defer f.Close()
	var st StandupStatus
	dec := json.NewDecoder(f)
	if err := dec.Decode(&st); err != nil {
		return fmt.Errorf("invalid standup.status.json: %w", err)
	}
	hostname, _ := readEnvHostname()
	stageStr := standupStageString(st.Stage)
	fmt.Printf("stage: %s\n", stageStr)
	fmt.Printf("status_code: %d\n", st.Sc)
	if hostname != "" {
		fmt.Printf("hostname: %s\n", hostname)
	}
	return nil
}

func (s *StandupStatusCmd) SetGlobalContext(g *shared.GlobalContext) {}

func (s *StandupStatusCmd) TweakOpts(opts *shared.GlobalCLIConfigOpts) {
	opts.SkipConfig = true
	opts.SkipNetwork = true
	opts.NoStartupMsg = true
}

var _ shared.CLIApp = (*StandupStatusCmd)(nil)

func init() {
	AddCmd(&StandupStatusCmd{})
}
