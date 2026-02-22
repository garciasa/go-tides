package cmd

import (
	"fmt"

	"github.com/garciasa/go-tides/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config [station-id]",
	Short: "Set the default station ID",
	Long:  `Set the default station ID that will be used when no station is specified.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg := &config.Config{
			DefaultStationID: args[0],
		}

		if err := config.Save(cfg); err != nil {
			fmt.Printf("Error saving configuration: %v\n", err)
			return
		}

		fmt.Printf("Default station ID set to: %s\n", args[0])
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
}
