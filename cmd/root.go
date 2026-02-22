package cmd

import (
	"fmt"
	"time"

	"github.com/garciasa/go-tides/config"
	"github.com/garciasa/go-tides/tides"
	"github.com/spf13/cobra"
)

const defaultStationID = "IEEABWC140_0000_0300"

var stationID string

var rootCmd = &cobra.Command{
	Use:   "go-tides",
	Short: "Get tide information for your location",
	Long:  `A CLI tool to fetch and display tide predictions from the Marine Institute.`,
	Run: func(cmd *cobra.Command, args []string) {
		today := time.Now()
		tomorrow := today.AddDate(0, 0, 1)

		// Automatically append _MODELLED if not present
		if len(stationID) < 9 || stationID[len(stationID)-9:] != "_MODELLED" {
			stationID = stationID + "_MODELLED"
		}

		data, err := tides.GetTides(stationID, today, tomorrow)
		if err != nil {
			fmt.Printf("Error fetching tides: %v\n", err)
			return
		}

		tideData := tides.MinMaxTide(data)

		for _, d := range tideData {
			fmt.Println(d.Time, d.Tide)
		}
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Load saved default station ID from config
	cfg, err := config.Load()
	if err == nil && cfg.DefaultStationID != "" {
		rootCmd.Flags().StringVarP(&stationID, "station", "s", cfg.DefaultStationID, "Station ID to fetch tide data for")
	} else {
		rootCmd.Flags().StringVarP(&stationID, "station", "s", defaultStationID, "Station ID to fetch tide data for")
	}
}
