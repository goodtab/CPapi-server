package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var serverCfgPath string

func main() {
	rootCmd := &cobra.Command{}
	rootCmd.PersistentFlags().StringVar(&serverCfgPath, "config", "", "set server config")
	rootCmd.AddCommand(createUserCmd, fixFsCmd,
		fixChannelCmd, fixUserKbCmd,
		fixAppraiseCmd, fixChannelStateCmd,
		fixProjectCmd, fixExpertQaCmd,
		rebuildSearchCmd)
	err := rootCmd.Execute()
	if err != nil {
		fmt.Println(err)
	}
}
