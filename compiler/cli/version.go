package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var compilerVersion = "v0.1.0"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Version of the naos compiler",
	Long:  "Outputs the current version of the naos compiler",
	Args:  cobra.ExactArgs(0),
	Run: func(cmd *cobra.Command, args []string) {
		if isVerboseOutput {
			fmt.Printf("Naos compiler version %s\n", compilerVersion)
		} else {
			fmt.Println(compilerVersion)
		}
	},
}

func init() {}
