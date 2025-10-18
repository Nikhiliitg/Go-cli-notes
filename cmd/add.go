package cmd
import (
    "fmt"
    "github.com/spf13/cobra"
    "go-cli-notes/notes"
)

var addCmd = &cobra.Command{
    Use:   "add",
    Short: "Add a new note",
    Run: func(cmd *cobra.Command, args []string) {
        if len(args) < 1 {
            fmt.Println("Please provide note content")
            return
        }
        note := args[0]
        notes.AddNote(note)
        fmt.Println("Note added successfully!")
    },
}

func init() {
    rootCmd.AddCommand(addCmd)
}