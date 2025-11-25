package cmd

import (
	"fmt"
	"linote/pkg/note"
	"time"

	"github.com/gen2brain/beeep"
	"github.com/spf13/cobra"
)

var remindCmd = &cobra.Command{
	Use:   "remind",
	Short: "Check for due notes and send notifications",
	Run: func(cmd *cobra.Command, args []string) {
		notes, err := note.LoadNotes()
		if err != nil {
			fmt.Println("Error loading notes:", err)
			return
		}

		now := time.Now()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

		for _, n := range notes {
			if n.DueDate.IsZero() {
				continue
			}

			dueDate := time.Date(n.DueDate.Year(), n.DueDate.Month(), n.DueDate.Day(), 0, 0, 0, 0, n.DueDate.Location())
			daysUntilDue := int(dueDate.Sub(today).Hours() / 24)

			switch n.ReminderType {
			case note.OnDueDate:
				if dueDate.Equal(today) {
					sendNotification(n.Title, fmt.Sprintf("Your note '%s' is due today!", n.Title))
				}
			case note.Daily:
				if daysUntilDue >= 0 && daysUntilDue <= 7 {
					sendNotification(n.Title, fmt.Sprintf("Your note '%s' is due in %d days.", n.Title, daysUntilDue))
				}
			case note.Weekly:
				if daysUntilDue >= 0 && daysUntilDue <= 30 && now.Weekday() == time.Sunday {
					sendNotification(n.Title, fmt.Sprintf("Your note '%s' is due in %d days.", n.Title, daysUntilDue))
				}
			}
		}
	},
}

func sendNotification(title, message string) {
	err := beeep.Notify(title, message, "")
	if err != nil {
		fmt.Println("Error sending notification:", err)
	}
}

func init() {
	rootCmd.AddCommand(remindCmd)
}
