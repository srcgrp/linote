package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Run linote as a daemon to send reminders",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Linote daemon started. Checking for reminders every hour.")
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()

		for range ticker.C {
			remindCmd.Run(cmd, args)
		}
	},
}

func init() {
	rootCmd.AddCommand(daemonCmd)
}
