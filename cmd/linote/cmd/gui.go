package cmd

import (
	"linote/gui"

	"github.com/spf13/cobra"
)

var guiCmd = &cobra.Command{
	Use:   "gui",
	Short: "Launch the Linote GUI",
	Run: func(cmd *cobra.Command, args []string) {
		g := gui.Gui{}
		g.Show()
	},
}

func init() {
	rootCmd.AddCommand(guiCmd)
}