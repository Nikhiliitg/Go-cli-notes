package cmd

import (
    "fmt"
    "github.com/spf13/cobra"
    "go-cli-notes/notes"
)

var listCmd = &cobra.Command{
    Use:   "list",
    Short: "List all notes",
    Run: func(cmd *cobra.Command, args []string) {
        notesList := notes.ReadNotes()
        for i, note := range notesList {
            fmt.Printf("%d: %s\n", i+1, note)
        }
    },
}

func init() {
    rootCmd.AddCommand(listCmd)
}
