package cmd

import (
	"fmt"

	"github.com/marjamis/advent-of-code/internal/pkg/advent2026"
	"github.com/marjamis/advent-of-code/pkg/helpers"
	"github.com/spf13/cobra"
)

const dataDirectory2026 = "./test/advent2026/"

var days2026 = map[string]day{
	"01": {
		Function: func() {
			data := helpers.ReadIntArray(dataDirectory2026 + "day1.txt")
			fmt.Println(advent2026.Day1Part1(data))
			fmt.Println(advent2026.Day1Part2(data))
		}},
}

// year2022Cmd represents the year2022 command
var year2026Cmd = &cobra.Command{
	Use:   "year2026",
	Short: "Runs through the each advent day for the year",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("2026 called")
		printAllDaysOutput(cmd, args)
	},
}

func init() {
	rootCmd.AddCommand(year2026Cmd)
	addDaySubCommandToYearCommand(year2026Cmd, days2026)
}
