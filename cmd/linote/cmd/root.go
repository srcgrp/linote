package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "linote",
	Short: "Linote is a lightweight notes and reminders app for Linux.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Welcome to Linote!")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
