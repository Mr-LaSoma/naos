package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var isVerboseOutput bool
var colorMode string

var rootShort = "Root comand for the naos compiler"
var rootLong = "Root comand for the cli compiler of naos, made by Lavinia Valentini and Federico Giuliani"
var rootCmd = &cobra.Command{
	Use:    "root",
	Short:  rootShort,
	Long:   rootLong,
	Hidden: true,
	Run: func(cmd *cobra.Command, args []string) {
		if !isVerboseOutput {
			fmt.Println(rootShort)
		} else {
			fmt.Println(rootLong)
		}
	},
}

func Run() error { return rootCmd.Execute() }

func init() {
	rootCmd.AddCommand(versionCmd, buildCmd)
	rootCmd.PersistentFlags().BoolVarP(&isVerboseOutput, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().StringVarP(&colorMode, "color", "c", "auto", "color mode of outputs (always|never|auto)")
}

func colorModeStringToEnum() {}