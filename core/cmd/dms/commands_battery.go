package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/duxlabs-dev/dux-shell/core/internal/battery"
	"github.com/spf13/cobra"
)

var batteryCmd = &cobra.Command{
	Use:   "battery",
	Short: "Display battery information",
}

var batteryListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all battery devices",
	Long:  "List all available battery devices with their current status and charge level",
	Run:   runBatteryList,
}

var batteryListJSON bool

func init() {
	batteryCmd.AddCommand(batteryListCmd)

	batteryListCmd.Flags().BoolVarP(&batteryListJSON, "json", "j", false, "Output battery information in JSON format")
}

func runBatteryList(cmd *cobra.Command, args []string) {
	ps := battery.NewPowerSupply()

	switch {
	case batteryListJSON:
		res, err := ps.BatteryListJSON()
		if err != nil {
			return
		}

		if len(res) == 0 {
			fmt.Println("No battery devices found.")
			return
		}

		if err := json.NewEncoder(os.Stdout).Encode(res); err != nil {
			return
		}
	default:
		res, err := ps.BatteryList()
		if err != nil {
			return
		}

		if len(res) == 0 {
			fmt.Println("No battery devices found.")
			return
		}

		for _, device := range res {
			fmt.Printf("%s\n", device)
		}
	}
}
