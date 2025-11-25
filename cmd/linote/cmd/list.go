package cmd

import (
	"fmt"
	"linote/pkg/category"
	"linote/pkg/note"
	"strings"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all notes",
	Run: func(cmd *cobra.Command, args []string) {
		notes, err := note.LoadNotes()
		if err != nil {
			fmt.Println("Error loading notes:", err)
			return
		}

	
categories, err := category.LoadCategories()
		if err != nil {
			fmt.Println("Error loading categories:", err)
			return
		}

		if len(notes) == 0 {
			fmt.Println("No notes found.")
			return
		}

		for _, n := range notes {
			fmt.Printf("ID: %d\n", n.ID)
			fmt.Printf("Title: %s\n", n.Title)
			fmt.Printf("Content: %s\n", n.Content)
			fmt.Printf("Link: %s\n", n.Link)
			if !n.DueDate.IsZero() {
				fmt.Printf("Due Date: %s\n", n.DueDate.Format("2006-01-02"))
			}
			fmt.Printf("Reminder Type: %s\n", n.ReminderType)
			categoryName := ""
			for _, c := range categories {
				if c.ID == n.CategoryID {
					categoryName = c.Name
					break
				}
			}
			fmt.Printf("Category: %s\n", categoryName)
			fmt.Printf("Labels: %s\n", strings.Join(n.Labels, ", "))
			fmt.Printf("Created At: %s\n", n.CreatedAt.Format("2006-01-02 15:04:05"))
			fmt.Println("--------------------")
		}
	},
}


func init() {
	rootCmd.AddCommand(listCmd)
}