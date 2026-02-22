package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available counties",
	Long:  `Display a list of all counties that have beach tide data.`,
	Run: func(cmd *cobra.Command, args []string) {
		beaches, err := loadBeaches()
		if err != nil {
			fmt.Printf("Error loading beach data: %v\n", err)
			return
		}

		counties := getUniqueCounties(beaches)

		fmt.Println("Available counties:")
		for _, county := range counties {
			fmt.Printf("  %s\n", county)
		}
	},
}

func getUniqueCounties(beaches []Beach) []string {
	countyMap := make(map[string]bool)

	for _, beach := range beaches {
		countyMap[beach.Location] = true
	}

	var counties []string
	for county := range countyMap {
		counties = append(counties, county)
	}

	sort.Strings(counties)
	return counties
}

func init() {
	rootCmd.AddCommand(listCmd)
}
