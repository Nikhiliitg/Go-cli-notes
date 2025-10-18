package cmd

import (
    "fmt"
    "github.com/spf13/cobra"
    "go-cli-notes/notes"
    "strconv"
)

var viewCmd = &cobra.Command{
    Use:   "view [index]",
    Short: "View a note by its index",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        index, err := strconv.Atoi(args[0])
        if err != nil {
            fmt.Println("Invalid index. Must be a number.")
            return
        }
        note, err := notes.ViewNote(index)
        if err != nil {
            fmt.Println(err)
            return
        }
        fmt.Printf("%d: %s\n", index, note)
    },
}

func init() {
    rootCmd.AddCommand(viewCmd)
}
