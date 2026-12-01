package cmd

import (
	"fmt"
	"runtime/debug"

	"github.com/spf13/cobra"
)

var (
	Version string = ""
	Commit  string = ""
)

func resolveVersionInfo() (string, string) {
	version := Version
	commit := Commit

	if bi, ok := debug.ReadBuildInfo(); ok {
		if version == "" && bi.Main.Version != "" {
			version = bi.Main.Version
		}
		if commit == "" {
			for _, s := range bi.Settings {
				if s.Key == "vcs.revision" && s.Value != "" {
					if len(s.Value) > 7 {
						commit = s.Value[:7]
					} else {
						commit = s.Value
					}
					break
				}
			}
		}
	}

	if version == "" {
		version = "dev"
	}
	return version, commit
}

var versionCmd = &cobra.Command{
	Use:              "version",
	Short:            "Print the version number",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {},
	Run: func(cmd *cobra.Command, args []string) {
		v, c := resolveVersionInfo()
		if c != "" {
			fmt.Printf("version: %s commit: %s\n", v, c)
		} else {
			fmt.Printf("version: %s\n", v)
		}
	},
}

func init() {
	v, c := resolveVersionInfo()
	if c != "" {
		rootCmd.Version = fmt.Sprintf("%s (commit: %s)", v, c)
	} else {
		rootCmd.Version = v
	}
	rootCmd.AddCommand(versionCmd)
}
