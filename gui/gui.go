package gui

import (
	"fmt"
	"image/color"
	"linote/pkg/category"
	"linote/pkg/note"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/gen2brain/beeep"
)

type Gui struct {
	notes            []note.Note
	filteredNotes    []note.Note
	categories       []category.Category
	labels           []string
	list             *widget.List
	categoryList     *widget.List
	labelList        *widget.List
	selected         int
	selectedCategory int
	selectedLabel    string
	app              fyne.App
	win              fyne.Window
	content          *fyne.Container
}

func (g *Gui) Show() {
	g.app = app.New()
	g.win = g.app.NewWindow("Linote")
	g.selected = -1

	g.loadNotes()
	g.loadCategories()
	g.updateLabels()
	g.filteredNotes = g.notes

	g.categoryList = widget.NewList(
		func() int {
			return len(g.categories)
		},
		func() fyne.CanvasObject {
			return canvas.NewText("Template", theme.ForegroundColor())
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			text := o.(*canvas.Text)
			cat := g.categories[i]
			text.Text = cat.Name
			if cat.Color != "" {
				text.Color = hexToColor(cat.Color)
			} else {
				text.Color = theme.ForegroundColor() // Default color
			}
			text.Refresh()
		},
	)
	g.categoryList.OnSelected = func(id widget.ListItemID) {
		g.selectedCategory = g.categories[id].ID
		g.filterNotes()
	}

	g.labelList = widget.NewList(
		func() int {
			return len(g.labels)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("Template")
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(g.labels[i])
		},
	)
	g.labelList.OnSelected = func(id widget.ListItemID) {
		g.selectedLabel = g.labels[id]
		g.filterNotes()
	}

	g.list = widget.NewList(
		func() int {
			return len(g.filteredNotes)
		},
		func() fyne.CanvasObject {
			return widget.NewCard("Title", "Due Date", nil)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			card := o.(*widget.Card)
			card.SetTitle(g.filteredNotes[i].Title)
			if !g.filteredNotes[i].DueDate.IsZero() {
				card.SetSubTitle(fmt.Sprintf("Due: %s", g.filteredNotes[i].DueDate.Format("2006-01-02")))
			} else {
				card.SetSubTitle("")
			}
		},
	)

	g.list.OnSelected = func(id widget.ListItemID) {
		g.selected = id
		g.updateContent()
	}

	toolbar := widget.NewToolbar(
		widget.NewToolbarAction(theme.ContentAddIcon(), g.showAddDialog),
		widget.NewToolbarAction(theme.DocumentCreateIcon(), g.showEditDialog),
		widget.NewToolbarAction(theme.ContentRemoveIcon(), g.showDeleteDialog),
		widget.NewToolbarAction(theme.SettingsIcon(), g.showCategoryManager),
		widget.NewToolbarAction(theme.InfoIcon(), func() {
			err := beeep.Notify("Linote Test", "This is a test notification.", "")
			if err != nil {
				g.showCopyableErrorDialog(err)
			}
		}),
	)

	g.content = container.NewVBox(widget.NewLabel("Select a note to view its content"))

	notesAndContent := container.NewHSplit(g.list, g.content)
	notesAndContent.Offset = 0.5

	// New dynamic left panel
	dynamicListContainer := container.NewMax() // Use Max to allow content to fill

	categoryBtn := widget.NewButton("Categories", func() {
		dynamicListContainer.Objects = []fyne.CanvasObject{g.categoryList}
		dynamicListContainer.Refresh()
	})
	labelBtn := widget.NewButton("Labels", func() {
		dynamicListContainer.Objects = []fyne.CanvasObject{g.labelList}
		dynamicListContainer.Refresh()
	})

	// Initial state
	dynamicListContainer.Objects = []fyne.CanvasObject{g.categoryList}
	categoryBtn.Importance = widget.HighImportance

	// Function to update button importance
	updateButtonImportance := func(selectedBtn *widget.Button, otherBtn *widget.Button) {
		selectedBtn.Importance = widget.HighImportance
		otherBtn.Importance = widget.LowImportance
		categoryBtn.Refresh()
		labelBtn.Refresh()
	}

	categoryBtn.OnTapped = func() {
		dynamicListContainer.Objects = []fyne.CanvasObject{g.categoryList}
		dynamicListContainer.Refresh()
		updateButtonImportance(categoryBtn, labelBtn)
	}

	labelBtn.OnTapped = func() {
		dynamicListContainer.Objects = []fyne.CanvasObject{g.labelList}
		dynamicListContainer.Refresh()
		updateButtonImportance(labelBtn, categoryBtn)
	}

	leftPanel := container.NewVBox(
		container.NewHBox(categoryBtn, labelBtn),
		dynamicListContainer,
	)

	mainSplit := container.NewHSplit(leftPanel, notesAndContent)
	mainSplit.Offset = 0.2

	mainContent := container.NewBorder(toolbar, nil, nil, nil, mainSplit)

	g.win.SetContent(mainContent)
	g.win.Resize(fyne.NewSize(1000, 600))
	g.win.ShowAndRun()
}

func (g *Gui) filterNotes() {
	g.filteredNotes = []note.Note{}
	for _, n := range g.notes {
		catMatch := g.selectedCategory == 0 || n.CategoryID == g.selectedCategory
		labelMatch := g.selectedLabel == "" || contains(n.Labels, g.selectedLabel)
		if catMatch && labelMatch {
			g.filteredNotes = append(g.filteredNotes, n)
		}
	}
	g.list.Refresh()
}

func (g *Gui) updateLabels() {
	labelSet := make(map[string]struct{})
	for _, n := range g.notes {
		for _, l := range n.Labels {
			labelSet[l] = struct{}{}
		}
	}
	g.labels = []string{""} // Add empty for "all"
	for l := range labelSet {
		g.labels = append(g.labels, l)
	}
}

func (g *Gui) updateContent() {
	if g.selected == -1 || g.selected >= len(g.filteredNotes) {
		g.content.Objects = []fyne.CanvasObject{widget.NewLabel("Select a note to view its content")}
		g.content.Refresh()
		return
	}

	selectedNote := g.filteredNotes[g.selected]
	title := widget.NewLabel(selectedNote.Title)
	title.TextStyle = fyne.TextStyle{Bold: true}
	content := widget.NewLabel(selectedNote.Content)
	link := widget.NewHyperlink(selectedNote.Link, nil)
	dueDate := widget.NewLabel("")
	if !selectedNote.DueDate.IsZero() {
		dueDate.SetText(fmt.Sprintf("Due Date: %s", selectedNote.DueDate.Format("2006-01-02")))
	}
	reminderType := widget.NewLabel(fmt.Sprintf("Reminder: %s", selectedNote.ReminderType))
	categoryName := ""
	var categoryColor color.Color
	var categoryDescriptionText string
	for _, c := range g.categories {
		if c.ID == selectedNote.CategoryID {
			categoryName = c.Name
			if c.Color != "" {
				categoryColor = hexToColor(c.Color)
			}
			categoryDescriptionText = c.Description
			break
		}
	}
	categoryLabel := canvas.NewText(fmt.Sprintf("Category: %s", categoryName), theme.ForegroundColor())
	if categoryColor != nil {
		categoryLabel.Color = categoryColor
	}
	categoryDescription := widget.NewLabel(fmt.Sprintf("Description: %s", categoryDescriptionText))
	var labelChips []fyne.CanvasObject
	if len(selectedNote.Labels) > 0 {
		for _, l := range selectedNote.Labels {
			labelChips = append(labelChips, g.createChip(l, func(labelToRemove string) func() {
				return func() {
					g.removeLabelFromNote(selectedNote.ID, labelToRemove)
				}
			}(l)))
		}
	} else {
		labelChips = append(labelChips, widget.NewLabel("No labels"))
	}
	labelsContainer := container.NewHBox(labelChips...)
	stickyBtn := widget.NewButton("Make Sticky", func() {
		g.showStickyNoteWindow(selectedNote)
	})

	g.content.Objects = []fyne.CanvasObject{
		title,
		content,
		link,
		dueDate,
		reminderType,
		categoryLabel,
		categoryDescription,
		widget.NewLabel("Labels:"), // Add a header for labels
		labelsContainer,
		stickyBtn,
	}
	g.content.Refresh()
}

func (g *Gui) showStickyNoteWindow(n note.Note) {
	stickyWin := g.app.NewWindow("Sticky Note")
	stickyWin.SetContent(container.NewVBox(
		widget.NewLabelWithStyle(n.Title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		widget.NewLabel(n.Content),
	))
	stickyWin.SetPadded(true)
	stickyWin.Resize(fyne.NewSize(400, 300)) // Consistent size
	stickyWin.SetFixedSize(true)             // Prevent resizing
	stickyWin.Show()
}

func (g *Gui) loadNotes() {
	var err error
	g.notes, err = note.LoadNotes()
	if err != nil {
		fmt.Println("Error loading notes:", err)
	}
}

func (g *Gui) loadCategories() {
	var err error
	g.categories, err = category.LoadCategories()
	if err != nil {
		fmt.Println("Error loading categories:", err)
	}
}

func (g *Gui) getNewNoteID() int {
	maxID := 0
	for _, n := range g.notes {
		if n.ID > maxID {
			maxID = n.ID
		}
	}
	return maxID + 1
}

func (g *Gui) getNewCategoryID() int {
	maxID := 0
	for _, c := range g.categories {
		if c.ID > maxID {
			maxID = c.ID
		}
	}
	return maxID + 1
}

func (g *Gui) getCategoryOptions() []string {
	var options []string
	for _, c := range g.categories {
		options = append(options, c.Name)
	}
	return options
}

func (g *Gui) getLabelOptions() []string {
	var options []string
	for _, l := range g.labels {
		if l != "" {
			options = append(options, l)
		}
	}
	return options
}

func (g *Gui) showAddDialog() {
	addWin := g.app.NewWindow("Add Note")
	titleEntry := widget.NewEntry()
	contentEntry := widget.NewMultiLineEntry()
	linkEntry := widget.NewEntry()

	categorySelect := widget.NewSelect(g.getCategoryOptions(), func(s string) {})

	labelsContainer := container.NewVBox()
	selectedLabels := make(map[string]struct{})

	// Moved refreshLabelsContainer definition before its first call
	var refreshLabelsContainer func()
	refreshLabelsContainer = func() {
		labelsContainer.RemoveAll()
		var chips []fyne.CanvasObject
		for label := range selectedLabels {
			chip := g.createChip(label, func(l string) func() {
				return func() {
					delete(selectedLabels, l)
					refreshLabelsContainer()
				}
			}(label))
			chips = append(chips, chip)
		}
		labelsContainer.Add(container.NewHBox(chips...)) // Changed to NewHBox
		labelsContainer.Refresh()
	}

	addLabelEntry := widget.NewEntry()
	addLabelEntry.SetPlaceHolder("Add new label or select existing")

	addLabelBtn := widget.NewButton("Add", func() {
		newLabel := strings.TrimSpace(addLabelEntry.Text)
		if newLabel != "" {
			selectedLabels[newLabel] = struct{}{}
			addLabelEntry.SetText("")
			refreshLabelsContainer()
		}
	})

	existingLabelsSelect := widget.NewSelect(g.getLabelOptions(), func(s string) {
		if s != "" {
			selectedLabels[s] = struct{}{}
			refreshLabelsContainer()
		}
	})

	dueDateEntry := widget.NewEntry()
	dueDateEntry.Validator = func(s string) error {
		if s == "" {
			return nil
		}
		_, err := time.Parse("2006-01-02", s)
		return err
	}
	datePickerBtn := widget.NewButtonWithIcon("", theme.CalendarIcon(), func() {
		g.showDatePickerDialog(dueDateEntry, addWin)
	})

	reminderTypeRadio := widget.NewRadioGroup([]string{"none", "on_due_date", "daily", "weekly"}, nil)
	reminderTypeRadio.SetSelected("none")

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Title", Widget: titleEntry},
			{Text: "Content", Widget: contentEntry},
			{Text: "Link", Widget: linkEntry},
			{Text: "Category", Widget: categorySelect},
			{Text: "Labels", Widget: container.NewVBox(
				container.NewBorder(nil, nil, nil, addLabelBtn, addLabelEntry),
				existingLabelsSelect,
				labelsContainer,
			)},
			{Text: "Due Date", Widget: container.NewBorder(nil, nil, nil, datePickerBtn, dueDateEntry)},
			{Text: "Reminder Type", Widget: reminderTypeRadio},
		},
		OnSubmit: func() {
			var dueDate time.Time
			if dueDateEntry.Text != "" {
				var err error
				dueDate, err = time.Parse("2006-01-02", dueDateEntry.Text)
				if err != nil {
					fmt.Println("Error parsing due date:", err)
					return
				}
			}

			var categoryID int
			for _, c := range g.categories {
				if c.Name == categorySelect.Selected {
					categoryID = c.ID
					break
				}
			}

			var labels []string
			for l := range selectedLabels {
				labels = append(labels, l)
			}

			newNote := note.Note{
				ID:           g.getNewNoteID(),
				Title:        titleEntry.Text,
				Content:      contentEntry.Text,
				Link:         linkEntry.Text,
				DueDate:      dueDate,
				ReminderType: note.ReminderType(reminderTypeRadio.Selected),
				CategoryID:   categoryID,
				Labels:       labels,
				CreatedAt:    time.Now(),
			}
			g.notes = append(g.notes, newNote)
			if err := note.SaveNotes(g.notes); err != nil {
				fmt.Println("Error saving notes:", err)
				return
			}
			g.updateLabels()
			g.filterNotes()
			g.list.Refresh()
			g.labelList.Refresh()
			addWin.Close()
		},
	}

	addWin.SetContent(form)
	addWin.Resize(fyne.NewSize(500, 500)) // Consistent size
	addWin.SetFixedSize(true)             // Prevent resizing
	addWin.Show()
}

func (g *Gui) showEditDialog() {
	if g.selected == -1 || g.selected >= len(g.filteredNotes) {
		return
	}

	editWin := g.app.NewWindow("Edit Note")
	selectedNote := &g.filteredNotes[g.selected]

	titleEntry := widget.NewEntry()
	titleEntry.SetText(selectedNote.Title)
	contentEntry := widget.NewMultiLineEntry()
	contentEntry.SetText(selectedNote.Content)
	linkEntry := widget.NewEntry()
	linkEntry.SetText(selectedNote.Link)

	categorySelect := widget.NewSelect(g.getCategoryOptions(), func(s string) {})
	for _, c := range g.categories {
		if c.ID == selectedNote.CategoryID {
			categorySelect.SetSelected(c.Name)
			break
		}
	}

	labelsContainer := container.NewVBox()
	selectedLabels := make(map[string]struct{})
	for _, l := range selectedNote.Labels {
		selectedLabels[l] = struct{}{}
	}

	// Moved refreshLabelsContainer definition before its first call
	var refreshLabelsContainer func()
	refreshLabelsContainer = func() {
		labelsContainer.RemoveAll()
		var chips []fyne.CanvasObject
		for label := range selectedLabels {
			chip := g.createChip(label, func(l string) func() {
				return func() {
					delete(selectedLabels, l)
					refreshLabelsContainer()
				}
			}(label))
			chips = append(chips, chip)
		}
		labelsContainer.Add(container.NewHBox(chips...)) // Changed to NewHBox
		labelsContainer.Refresh()
	}
	refreshLabelsContainer() // Initial refresh to show existing labels

	addLabelEntry := widget.NewEntry()
	addLabelEntry.SetPlaceHolder("Add new label or select existing")

	addLabelBtn := widget.NewButton("Add", func() {
		newLabel := strings.TrimSpace(addLabelEntry.Text)
		if newLabel != "" {
			selectedLabels[newLabel] = struct{}{}
			addLabelEntry.SetText("")
			refreshLabelsContainer()
		}
	})

	existingLabelsSelect := widget.NewSelect(g.getLabelOptions(), func(s string) {
		if s != "" {
			selectedLabels[s] = struct{}{}
			refreshLabelsContainer()
		}
	})

	dueDateEntry := widget.NewEntry()
	if !selectedNote.DueDate.IsZero() {
		dueDateEntry.SetText(selectedNote.DueDate.Format("2006-01-02"))
	}
	dueDateEntry.Validator = func(s string) error {
		if s == "" {
			return nil
		}
		_, err := time.Parse("2006-01-02", s)
		return err
	}
	datePickerBtn := widget.NewButtonWithIcon("", theme.CalendarIcon(), func() {
		g.showDatePickerDialog(dueDateEntry, editWin)
	})
	reminderTypeRadio := widget.NewRadioGroup([]string{"none", "on_due_date", "daily", "weekly"}, nil)
	reminderTypeRadio.SetSelected(string(selectedNote.ReminderType))

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Title", Widget: titleEntry},
			{Text: "Content", Widget: contentEntry},
			{Text: "Link", Widget: linkEntry},
			{Text: "Category", Widget: categorySelect},
			{Text: "Labels", Widget: container.NewVBox(
				container.NewBorder(nil, nil, nil, addLabelBtn, addLabelEntry),
				existingLabelsSelect,
				labelsContainer,
			)},
			{Text: "Due Date", Widget: container.NewBorder(nil, nil, nil, datePickerBtn, dueDateEntry)},
			{Text: "Reminder Type", Widget: reminderTypeRadio},
		},
		OnSubmit: func() {
			var dueDate time.Time
			if dueDateEntry.Text != "" {
				var err error
				dueDate, err = time.Parse("2006-01-02", dueDateEntry.Text)
				if err != nil {
					fmt.Println("Error parsing due date:", err)
					return
				}
			}

			var categoryID int
			for _, c := range g.categories {
				if c.Name == categorySelect.Selected {
					categoryID = c.ID
					break
				}
			}

			var labels []string
			for l := range selectedLabels {
				labels = append(labels, l)
			}

			selectedNote.Title = titleEntry.Text
			selectedNote.Content = contentEntry.Text
			selectedNote.Link = linkEntry.Text
			selectedNote.DueDate = dueDate
			selectedNote.ReminderType = note.ReminderType(reminderTypeRadio.Selected)
			selectedNote.CategoryID = categoryID
			selectedNote.Labels = labels

			if err := note.SaveNotes(g.notes); err != nil {
				fmt.Println("Error saving notes:", err)
				return
			}
			g.updateLabels()
			g.filterNotes()
			g.list.Refresh()
			g.labelList.Refresh()
			editWin.Close()
		},
	}

	editWin.SetContent(form)
	editWin.Resize(fyne.NewSize(500, 500)) // Consistent size
	editWin.SetFixedSize(true)             // Prevent resizing
	editWin.Show()
}

func (g *Gui) showDeleteDialog() {
	if g.selected == -1 || g.selected >= len(g.filteredNotes) {
		return
	}

	dialog.ShowConfirm("Delete Note", "Are you sure you want to delete this note?", func(confirm bool) {
		if confirm {
			// Find the note in the main list and remove it
			noteToDelete := g.filteredNotes[g.selected]
			for i, n := range g.notes {
				if n.ID == noteToDelete.ID {
					g.notes = append(g.notes[:i], g.notes[i+1:]...)
					break
				}
			}

			if err := note.SaveNotes(g.notes); err != nil {
				fmt.Println("Error saving notes:", err)
				return
			}
			g.selected = -1
			g.updateLabels()
			g.filterNotes()
			g.list.Refresh()
			g.labelList.Refresh()
		}
	}, g.win)
}

func (g *Gui) showDatePickerDialog(entry *widget.Entry, parent fyne.Window) {
	var picker dialog.Dialog
	currentMonth := time.Now()

	monthLabel := widget.NewLabel(currentMonth.Format("January 2006"))
	calendar := container.NewGridWithColumns(7)

	var buildCalendar func(month time.Time)
	buildCalendar = func(month time.Time) {
		calendar.RemoveAll()
		days := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
		for _, day := range days {
			calendar.Add(widget.NewLabelWithStyle(day, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}))
		}

		firstDay := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
		lastDay := firstDay.AddDate(0, 1, -1).Day()
		startDay := int(firstDay.Weekday())

		for i := 0; i < startDay; i++ {
			calendar.Add(widget.NewLabel(""))
		}

		for day := 1; day <= lastDay; day++ {
			d := day
			btn := widget.NewButton(strconv.Itoa(d), func() {
				selectedDate := time.Date(month.Year(), month.Month(), d, 0, 0, 0, 0, time.UTC)
				entry.SetText(selectedDate.Format("2006-01-02"))
				picker.Hide()
			})
			if month.Year() == time.Now().Year() && month.Month() == time.Now().Month() && d == time.Now().Day() {
				btn.Importance = widget.HighImportance
			}
			calendar.Add(btn)
		}
	}

	prevMonthBtn := widget.NewButton("<", func() {
		currentMonth = currentMonth.AddDate(0, -1, 0)
		monthLabel.SetText(currentMonth.Format("January 2006"))
		buildCalendar(currentMonth)
	})
	nextMonthBtn := widget.NewButton(">", func() {
		currentMonth = currentMonth.AddDate(0, 1, 0)
		monthLabel.SetText(currentMonth.Format("January 2006"))
		buildCalendar(currentMonth)
	})

	buildCalendar(currentMonth)

	picker = dialog.NewCustom("Select Date", "Cancel", container.NewVBox(
		container.NewBorder(nil, nil, prevMonthBtn, nextMonthBtn, monthLabel),
		calendar,
	), parent)

	picker.Resize(fyne.NewSize(400, 400)) // Consistent size
	picker.Show()
}

func (g *Gui) showCopyableErrorDialog(err error) {
	entry := widget.NewMultiLineEntry()
	entry.SetText(err.Error())
	entry.Disable()

	dialog.ShowCustom("Error", "Close", container.NewScroll(entry), g.win)
}

func (g *Gui) showCategoryManager() {
	catWin := g.app.NewWindow("Category Manager")
	catWin.Resize(fyne.NewSize(500, 500)) // Consistent size
	catWin.SetFixedSize(true)             // Prevent resizing

	list := widget.NewList(
		func() int {
			return len(g.categories)
		},
		func() fyne.CanvasObject {
			return canvas.NewText("Template", theme.ForegroundColor())
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			text := o.(*canvas.Text)
			cat := g.categories[i]
			text.Text = cat.Name
			if cat.Color != "" {
				text.Color = hexToColor(cat.Color)
			} else {
				text.Color = theme.ForegroundColor() // Default color
			}
			text.Refresh()
		},
	)

	var selectedCat *category.Category
	list.OnSelected = func(id widget.ListItemID) {
		selectedCat = &g.categories[id]
	}

	addBtn := widget.NewButton("Add", func() {
		g.showAddCategoryDialog(list)
	})

	editBtn := widget.NewButton("Edit", func() {
		if selectedCat == nil {
			return
		}
		g.showEditCategoryDialog(selectedCat, list)
	})

	deleteBtn := widget.NewButton("Delete", func() {
		if selectedCat == nil {
			return
		}
		dialog.ShowConfirm("Delete Category", "Are you sure you want to delete this category?", func(ok bool) {
			if !ok {
				return
			}
			var newCategories []category.Category
			for _, c := range g.categories {
				if c.ID != selectedCat.ID {
					newCategories = append(newCategories, c)
				}
			}
			g.categories = newCategories
			if err := category.SaveCategories(g.categories); err != nil {
				dialog.ShowError(err, g.win)
				return
			}
			list.Refresh()
			g.categoryList.Refresh()
		}, catWin)
	})

	catWin.SetContent(container.NewBorder(
		container.NewHBox(addBtn, editBtn, deleteBtn), nil, nil, nil,
		list,
	))

	catWin.Show()
}

func (g *Gui) showAddCategoryDialog(list *widget.List) {
	addCatWin := g.app.NewWindow("Add Category")
	nameEntry := widget.NewEntry()
	var selectedColor color.Color
	var colorSet bool // Flag to track if a color has been explicitly selected
	colorBtn := widget.NewButton("Choose Color", nil) // Create button first with nil callback
	colorBtn.OnTapped = func() { // Assign callback after creation
		picker := dialog.NewColorPicker("Choose Color", "Choose a color for the category", func(c color.Color) {
			selectedColor = c
			colorSet = true
			colorBtn.SetText(colorToHex(selectedColor))
			colorBtn.Refresh() // Refresh the button to show the updated text
		}, addCatWin)
		picker.Show()
	}
	descriptionEntry := widget.NewMultiLineEntry()

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Name", Widget: nameEntry},
			{Text: "Color", Widget: colorBtn},
			{Text: "Description", Widget: descriptionEntry},
		},
		OnSubmit: func() {
			newCat := category.Category{
				ID:          g.getNewCategoryID(),
				Name:        nameEntry.Text,
				Description: descriptionEntry.Text,
			}
			if colorSet { // Only set color if it was explicitly chosen
				newCat.Color = colorToHex(selectedColor)
			}

			g.categories = append(g.categories, newCat)
			if err := category.SaveCategories(g.categories); err != nil {
				dialog.ShowError(err, g.win)
				return
			}
			list.Refresh()
			g.categoryList.Refresh()
			addCatWin.Close()
		},
	}

	addCatWin.SetContent(form)
	addCatWin.Resize(fyne.NewSize(500, 400)) // Consistent size
	addCatWin.SetFixedSize(true)             // Prevent resizing
	addCatWin.Show()
}

func (g *Gui) showEditCategoryDialog(cat *category.Category, list *widget.List) {
	editCatWin := g.app.NewWindow("Edit Category")
	nameEntry := widget.NewEntry()
	nameEntry.SetText(cat.Name)

	var selectedColor color.Color
	var colorSet bool // Flag to track if a color has been explicitly selected or was already present
	if cat.Color != "" {
		selectedColor = hexToColor(cat.Color)
		colorSet = true
	}

	colorBtn := widget.NewButton("Choose Color", nil) // Create button first with nil callback
	colorBtn.OnTapped = func() { // Assign callback after creation
		picker := dialog.NewColorPicker("Choose Color", "Choose a color for the category", func(c color.Color) {
			selectedColor = c
			colorSet = true
			colorBtn.SetText(colorToHex(selectedColor))
			colorBtn.Refresh() // Refresh the button to show the updated text
		}, editCatWin)
		picker.Show()
	}

	if colorSet { // Now colorBtn is initialized, so we can set its text
		colorBtn.SetText(cat.Color) // Display the hex code
	}

	descriptionEntry := widget.NewMultiLineEntry()
	descriptionEntry.SetText(cat.Description)

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Name", Widget: nameEntry},
			{Text: "Color", Widget: colorBtn},
			{Text: "Description", Widget: descriptionEntry},
		},
		OnSubmit: func() {
			cat.Name = nameEntry.Text
			cat.Description = descriptionEntry.Text
			if colorSet { // Only update color if it was set or changed
				cat.Color = colorToHex(selectedColor)
			} else {
				cat.Color = "" // Clear color if it was never set or explicitly cleared
			}

			if err := category.SaveCategories(g.categories); err != nil {
				dialog.ShowError(err, g.win)
				return
			}
			list.Refresh()
			g.categoryList.Refresh()
			editCatWin.Close()
		},
	}

	editCatWin.SetContent(form)
	editCatWin.Resize(fyne.NewSize(500, 400)) // Consistent size
	editCatWin.SetFixedSize(true)             // Prevent resizing
	editCatWin.Show()
}

func colorToHex(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02X%02X%02X", uint8(r>>8), uint8(g>>8), uint8(b>>8))
}

func hexToColor(hex string) color.Color {
	if len(hex) != 7 || hex[0] != '#' {
		return color.RGBA{0, 0, 0, 0} // Default to black or transparent for invalid hex
	}
	r, _ := strconv.ParseUint(hex[1:3], 16, 8)
	g, _ := strconv.ParseUint(hex[3:5], 16, 8)
	b, _ := strconv.ParseUint(hex[5:7], 16, 8)
	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 0xFF}
}

func splitLabels(labels string) []string {
	if labels == "" {
		return nil
	}
	return strings.Split(labels, ",")
}

func contains(s []string, e string) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}

// createChip creates a Fyne UI "chip" with a label and an optional close button.
func (g *Gui) createChip(label string, onRemove func()) fyne.CanvasObject {
	labelWidget := widget.NewLabel(label)
	labelWidget.TextStyle = fyne.TextStyle{Bold: true} // Make label text bold

	chipContent := []fyne.CanvasObject{labelWidget}

	if onRemove != nil {
		closeBtn := widget.NewButtonWithIcon("", theme.CancelIcon(), onRemove)
		closeBtn.Importance = widget.LowImportance // Make it less prominent
		chipContent = append(chipContent, closeBtn)
	}

	// A simple container for the chip, with some padding and a border/background for visual distinction
	chip := container.NewHBox(chipContent...)

	// Add a background to the chip for visual separation
	rect := canvas.NewRectangle(color.RGBA{R: 200, G: 200, B: 200, A: 255}) // Light grey background
	rect.CornerRadius = 5
	chipWithBackground := container.NewStack(rect, chip)

	return chipWithBackground
}


func (g *Gui) removeLabelFromNote(noteID int, labelToRemove string) {
	for i, n := range g.notes {
		if n.ID == noteID {
			var newLabels []string
			for _, l := range n.Labels {
				if l != labelToRemove {
					newLabels = append(newLabels, l)
				}
			}
			g.notes[i].Labels = newLabels
			if err := note.SaveNotes(g.notes); err != nil {
				fmt.Println("Error saving notes after label removal:", err)
			}
			g.updateLabels()
			g.filterNotes()
			g.list.Refresh()
			g.labelList.Refresh()
			g.updateContent() // Refresh the displayed content of the selected note
			return
		}
	}
}
