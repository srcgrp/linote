package cmd

import (
	"fmt"
	"linote/pkg/category"
	"linote/pkg/note"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new note",
	Run: func(cmd *cobra.Command, args []string) {
		title, _ := cmd.Flags().GetString("title")
		content, _ := cmd.Flags().GetString("content")
		link, _ := cmd.Flags().GetString("link")
		dueDateStr, _ := cmd.Flags().GetString("due-date")
		reminderType, _ := cmd.Flags().GetString("reminder-type")
		categoryName, _ := cmd.Flags().GetString("category")
		labels, _ := cmd.Flags().GetString("labels")

		var dueDate time.Time
		if dueDateStr != "" {
			var err error
			dueDate, err = time.Parse("2006-01-02", dueDateStr)
			if err != nil {
				fmt.Println("Error parsing due date:", err)
				return
			}
		}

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

		var categoryID int
		for _, c := range categories {
			if c.Name == categoryName {
				categoryID = c.ID
				break
			}
		}

		if categoryID == 0 && categoryName != "" {
			newCat := category.Category{
				ID:   len(categories) + 1,
				Name: categoryName,
			}
			categories = append(categories, newCat)
			if err := category.SaveCategories(categories); err != nil {
				fmt.Println("Error saving categories:", err)
				return
			}
			categoryID = newCat.ID
		}

		newNote := note.Note{
			ID:           len(notes) + 1,
			Title:        title,
			Content:      content,
			Link:         link,
			DueDate:      dueDate,
			ReminderType: note.ReminderType(reminderType),
			CategoryID:   categoryID,
			Labels:       splitLabels(labels),
			CreatedAt:    time.Now(),
		}

		notes = append(notes, newNote)

		if err := note.SaveNotes(notes); err != nil {
			fmt.Println("Error saving notes:", err)
			return
		}

		fmt.Println("Note added successfully!")
	},
}

func splitLabels(labels string) []string {
	if labels == "" {
		return nil
	}
	return strings.Split(labels, ",")
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringP("title", "t", "", "Title of the note")
	addCmd.Flags().StringP("content", "c", "", "Content of the note")
	addCmd.Flags().StringP("link", "l", "", "Link to attach to the note")
	addCmd.Flags().StringP("due-date", "d", "", "Due date of the note (e.g., 2006-01-02)")
	addCmd.Flags().StringP("reminder-type", "r", "none", "Reminder type (none, on_due_date, daily, weekly)")
	addCmd.Flags().StringP("category", "g", "", "Category of the note")
	addCmd.Flags().String("labels", "", "Comma-separated labels for the note")
	addCmd.MarkFlagRequired("title")
}
