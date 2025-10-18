package cmd

import (
    "fmt"
    "github.com/spf13/cobra"
    "go-cli-notes/notes"
    "strconv"
)

var deleteCmd = &cobra.Command{
    Use:   "delete [index]",
    Short: "Delete a note by its index",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        index, err := strconv.Atoi(args[0])
        if err != nil {
            fmt.Println("Invalid index. Must be a number.")
            return
        }
        err = notes.DeleteNote(index)
        if err != nil {
            fmt.Println(err)
            return
        }
        fmt.Println("Note deleted successfully!")
    },
}

func init() {
    rootCmd.AddCommand(deleteCmd)
}
