# Linote - A Lightweight Note-Taking Application

Linote is a simple, cross-platform desktop note-taking application built with Go and Fyne. It allows users to create, organize, and manage their notes with categories and labels, and set reminders.

## Features

*   **Create and Edit Notes:** Easily add new notes with titles, content, links, due dates, and reminder types.
*   **Categorization:** Organize notes into custom categories with distinct colors and descriptions.
*   **Labeling:** Add multiple labels to notes for flexible organization and filtering.
*   **Filtering:** Filter notes by category and label to quickly find what you need.
*   **Sticky Notes:** Display important notes as always-on-top sticky windows.
*   **Notifications:** Receive reminders for due dates. (Note: Notification functionality might depend on OS integration).
*   **Cross-Platform:** Built with Fyne, Linote aims to run seamlessly across various desktop operating systems.

## Purpose

The primary purpose of Linote is to provide a straightforward and efficient tool for personal note management. It focuses on simplicity and speed, allowing users to quickly jot down ideas, tasks, and important information without unnecessary complexity. The categorization and labeling features enable effective organization, while reminders help users stay on top of their commitments.

## Getting Started

### Prerequisites

*   Go (version 1.16 or higher)
*   Fyne dependencies (usually handled by `go mod tidy` and `go run`, but some OS-specific dependencies might be needed for Fyne applications. Refer to [Fyne documentation](https://developer.fyne.io/started/index.html) for details.)

### Installation

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/YOUR_USERNAME/linote.git
    cd linote
    ```

2.  **Run the application:**
    ```bash
    go run ./cmd/linote
    ```

3.  **Build the application (optional):**
    To create a standalone executable:
    ```bash
    go build -o linote ./cmd/linote
    ```
    You can then run the executable:
    ```bash
    ./linote
    ```

## Usage

*   **Adding a Note:** Click the "+" icon in the toolbar to open the "Add Note" dialog. Fill in the details and click "Submit".
*   **Editing a Note:** Select a note from the list and click the "pencil" icon in the toolbar to open the "Edit Note" dialog.
*   **Deleting a Note:** Select a note from the list and click the "trash can" icon in the toolbar.
*   **Managing Categories:** Click the "gear" icon in the toolbar to open the "Category Manager". Here you can add, edit, and delete categories.
*   **Filtering Notes:** Use the "Categories" and "Labels" buttons in the left panel to switch between filtering options. Select a category or label from the respective list to filter your notes.
*   **Sticky Notes:** Select a note and click the "Make Sticky" button to display it in a separate, always-on-top window.

## Todo

*   Improve UX forms
*   Add night and light mode
*   MCP integration
*   Add LLM to enhance note details
*   Add global search in texts and categories and labels

## Contributing

Contributions are welcome! If you find a bug or have a feature request, please open an issue. If you'd like to contribute code, please fork the repository and submit a pull request.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
