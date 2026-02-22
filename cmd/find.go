package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

type Beach struct {
	BWID     string  `json:"BWID"`
	Label    string  `json:"Label"`
	Location string  `json:"Location"`
	Easting  float64 `json:"Easting"`
	Northing float64 `json:"Northing"`
	Shape    string  `json:"Shape"`
}

var findCmd = &cobra.Command{
	Use:   "find [county]",
	Short: "Find station IDs for beaches in a county",
	Long:  `Search for beaches and their station IDs by county name.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		county := args[0]

		beaches, err := loadBeaches()
		if err != nil {
			fmt.Printf("Error loading beach data: %v\n", err)
			return
		}

		results := findBeachesByCounty(beaches, county)

		if len(results) == 0 {
			fmt.Printf("No beaches found for county: %s\n", county)
			return
		}

		fmt.Printf("Beaches in %s:\n\n", county)
		for _, beach := range results {
			fmt.Printf("%-30s %s\n", beach.Label, beach.BWID)
		}
	},
}

func loadBeaches() ([]Beach, error) {
	data, err := os.ReadFile("tides.json")
	if err != nil {
		return nil, err
	}

	var beaches []Beach
	err = json.Unmarshal(data, &beaches)
	if err != nil {
		return nil, err
	}

	return beaches, nil
}

func findBeachesByCounty(beaches []Beach, county string) []Beach {
	var results []Beach
	countyLower := strings.ToLower(county)

	for _, beach := range beaches {
		if strings.ToLower(beach.Location) == countyLower {
			results = append(results, beach)
		}
	}

	return results
}

func init() {
	rootCmd.AddCommand(findCmd)
}
